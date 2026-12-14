package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"vibe_market/backend/pkg/database"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	orderContract "vibe_market/backend/contracts/order"
	"vibe_market/backend/contracts/stock"
	"vibe_market/backend/services/order/internal/common"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type OrderRepoPostgres struct {
	db            *sql.DB
	pickupClient  auth.PickupPointServiceClient
	catalogClient catalog.CatalogServiceClient
	stockClient   stock.StockServiceClient
	checkoutSlots chan struct{}
}

func NewOrderRepo(db *sql.DB, pickupClient auth.PickupPointServiceClient, catalogClient catalog.CatalogServiceClient, stockClient stock.StockServiceClient) *OrderRepoPostgres {
	return &OrderRepoPostgres{db: db, pickupClient: pickupClient, catalogClient: catalogClient, stockClient: stockClient, checkoutSlots: make(chan struct{}, 10)}
}

func (r *OrderRepoPostgres) SetStatus(ctx context.Context, buyerID, orderID, statusID int64) error {
	ctx, cancel := database.Timeout(ctx)
	defer cancel()
	query := `UPDATE "order" SET order_status_id = $2, updated_at = NOW()
		WHERE id = $1 AND buyer_id = $3 AND EXISTS (SELECT 1 FROM order_status WHERE id = $2)`
	result, err := r.db.ExecContext(ctx, query, orderID, statusID, buyerID)
	if err != nil {
		return fmt.Errorf("не удалось обновить статус заказа: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("не удалось получить количество обновленных заказов: %w", err)
	}
	if rowsAffected > 0 {
		return nil
	}
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM "order" WHERE id = $1)`, orderID).Scan(&exists); err != nil {
		return fmt.Errorf("не удалось проверить существование заказа: %w", err)
	}
	if !exists {
		return domain.ErrOrderNotFound
	}
	var ownsOrder bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM "order" WHERE id = $1 AND buyer_id = $2)`, orderID, buyerID).Scan(&ownsOrder); err != nil {
		return fmt.Errorf("не удалось проверить владельца заказа: %w", err)
	}
	if !ownsOrder {
		return domain.ErrOrderForbidden
	}
	return domain.ErrOrderStatusNotFound
}

type basketItemInternal struct {
	ProductID int64
	Count     int
}

const (
	decisionPending = "pending"
	decisionCommit  = "commit"
	decisionCancel  = "cancel"
)

type stockOperation struct {
	OperationID string
	Decision    string
	Attempt     int64
}

func (r *OrderRepoPostgres) CreateOrderTx(
	ctx context.Context,
	buyerID int64,
	pickupPointID int64,
	promoCode string,
) (int64, []domain.ProductBasketError, error) {
	return r.CreateOrderWithLimitsTx(ctx, buyerID, pickupPointID, promoCode, domain.OrderLimits{})
}

func (r *OrderRepoPostgres) CreateOrderWithLimitsTx(
	ctx context.Context,
	buyerID int64,
	pickupPointID int64,
	promoCode string,
	limits domain.OrderLimits,
) (resultID int64, resultErrors []domain.ProductBasketError, resultErr error) {
	ctx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()
	if r.pickupClient == nil || r.catalogClient == nil || r.stockClient == nil {
		return 0, nil, errors.New("checkout gRPC clients are not configured")
	}
	select {
	case r.checkoutSlots <- struct{}{}:
		defer func() { <-r.checkoutSlots }()
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	queryItems := `
		SELECT bp.product_id, bp.count
		FROM basket b
		JOIN basket_product bp ON bp.basket_id = b.id
		WHERE b.buyer_id = $1
		FOR UPDATE OF bp;
	`

	rows, err := tx.QueryContext(ctx, queryItems, buyerID)
	if err != nil {
		return 0, nil, fmt.Errorf("select basket items for order: %w", err)
	}

	items := make([]basketItemInternal, 0)
	for rows.Next() {
		var it basketItemInternal
		if err := rows.Scan(
			&it.ProductID,
			&it.Count,
		); err != nil {
			rows.Close()
			return 0, nil, fmt.Errorf("scan basket item: %w", err)
		}
		items = append(items, it)
	}
	rows.Close()

	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("rows error: %w", err)
	}

	if len(items) == 0 {
		return 0, nil, domain.ErrOrderBasketEmpty
	}

	if limits.MaxItems > 0 {
		totalItems := 0
		for _, it := range items {
			totalItems += it.Count
		}
		if totalItems > limits.MaxItems {
			return 0, nil, domain.ErrOrderMaxItemsExceeded
		}
	}

	pickup, err := r.pickupClient.GetPickupPointsByIDs(ctx, &auth.GetPickupPointsByIDsRequest{PickupPointIDs: []int64{pickupPointID}})
	if err != nil {
		return 0, nil, fmt.Errorf("check pickup point through auth: %w", err)
	}
	if len(pickup.PickupPoints) != 1 {
		return 0, nil, domain.ErrPickupPointInvalid
	}

	productIDs := make([]int64, 0, len(items))
	for _, item := range items {
		productIDs = append(productIDs, item.ProductID)
	}
	productsResponse, err := r.catalogClient.GetProducts(ctx, &catalog.GetProductsRequest{ProductIDs: productIDs})
	if err != nil {
		return 0, nil, fmt.Errorf("get products through catalog: %w", err)
	}
	products := make(map[int64]catalog.Product, len(productsResponse.Products))
	for _, product := range productsResponse.Products {
		products[product.ID] = product
	}
	stockErrors := make([]domain.ProductBasketError, 0)
	for _, item := range items {
		product, ok := products[item.ProductID]
		if !ok || int(product.AvailableCount) < item.Count {
			stockErrors = append(stockErrors, domain.ProductBasketError{ProductID: item.ProductID, Name: product.Name, Seller: product.SellerName, ErrMessage: "товары закончились или их недостаточно на складе"})
		}
	}
	if len(stockErrors) > 0 {
		return 0, stockErrors, domain.ErrOrderStockInsufficient
	}

	var promo *catalog.Promocode
	var promoID *int64

	cleanPromo := strings.TrimSpace(promoCode)
	if cleanPromo != "" {
		response, promoErr := r.catalogClient.GetPromocode(ctx, &catalog.GetPromocodeRequest{Code: cleanPromo})
		if promoErr != nil || response == nil || response.Promocode == nil {
			if promoErr != nil {
				if status.Code(promoErr) == codes.NotFound {
					return 0, nil, domain.ErrPromocodeInvalid
				}
				return 0, nil, fmt.Errorf("check promocode through catalog: %w", promoErr)
			}
			return 0, nil, domain.ErrPromocodeInvalid
		}
		promo = response.Promocode
		promoID = &promo.ID
	}

	operationBytes := make([]byte, 16)
	if _, err := rand.Read(operationBytes); err != nil {
		return 0, nil, fmt.Errorf("не удалось создать идентификатор операции: %w", err)
	}
	operationBytes[6] = operationBytes[6]&0x0f | 0x40
	operationBytes[8] = operationBytes[8]&0x3f | 0x80
	operationID := fmt.Sprintf("%x-%x-%x-%x-%x", operationBytes[:4], operationBytes[4:6], operationBytes[6:8], operationBytes[8:10], operationBytes[10:])
	reserveItems := make([]*stock.ReserveItem, 0, len(items))
	for _, item := range items {
		reserveItems = append(reserveItems, &stock.ReserveItem{ProductID: item.ProductID, Quantity: int64(item.Count)})
	}
	requestItems, err := json.Marshal(reserveItems)
	if err != nil {
		return 0, nil, fmt.Errorf("сериализация журнала резервирования: %w", err)
	}
	if err := r.insertStockJournal(ctx, operationID, requestItems); err != nil {
		return 0, nil, err
	}
	var decision string
	if err := tx.QueryRowContext(ctx, `SELECT decision FROM stock_operation_journal WHERE operation_id = $1 FOR UPDATE`, operationID).Scan(&decision); err != nil {
		return 0, nil, fmt.Errorf("заблокировать журнал резервирования: %w", err)
	}
	if decision != decisionPending {
		return 0, nil, errors.New("операция резервирования уже завершена")
	}
	reservation, err := r.stockClient.Reserve(ctx, &stock.ReserveRequest{OperationID: operationID, Items: reserveItems})
	if err != nil {
		if status.Code(err) == codes.FailedPrecondition || status.Code(err) == codes.NotFound {
			for _, item := range items {
				product := products[item.ProductID]
				stockErrors = append(stockErrors, domain.ProductBasketError{ProductID: item.ProductID, Name: product.Name, Seller: product.SellerName, ErrMessage: "товары закончились или их недостаточно на складе"})
			}
			return 0, stockErrors, domain.ErrOrderStockInsufficient
		}
		return 0, nil, fmt.Errorf("reserve stock: %w", err)
	}
	if reservation == nil || reservation.Status != "reserved" {
		return 0, nil, domain.ErrOrderStockInsufficient
	}

	snapshots := make(map[int64]*stock.ProductSnapshot, len(reservation.Items))
	for _, snapshot := range reservation.Items {
		if snapshot != nil {
			snapshots[snapshot.ProductID] = snapshot
		}
	}
	totalKopecks := 0
	for _, item := range items {
		snapshot := snapshots[item.ProductID]
		if snapshot == nil || snapshot.Quantity != int64(item.Count) {
			return 0, nil, fmt.Errorf("некорректный ответ резерва для товара %d", item.ProductID)
		}
		unitPrice := common.CalcPriceWithDiscount(int(snapshot.Price), uint(snapshot.Discount))
		if promo != nil && (promo.AvailableCategoryID == nil || *promo.AvailableCategoryID == snapshot.CategoryID) {
			unitPrice = common.CalcPriceWithDiscount(unitPrice, uint(promo.Discount))
		}
		totalKopecks += unitPrice * item.Count
	}
	if limits.MinAmount > 0 && float64(totalKopecks)/100.0 < limits.MinAmount {
		return 0, nil, domain.ErrOrderMinAmountNotMet
	}

	var orderID int64
	createOrderQuery := `
		INSERT INTO "order" (buyer_id, order_status_id, promocode_id, pickup_point_id, stock_operation_id)
		VALUES ($1, 1, $2, $3, $4)
		RETURNING id;
	`
	err = tx.QueryRowContext(ctx, createOrderQuery, buyerID, promoID, pickupPointID, operationID).Scan(&orderID)
	if err != nil {
		return 0, nil, fmt.Errorf("insert order: %w", err)
	}

	for _, it := range items {
		product := snapshots[it.ProductID]
		unitPrice := common.CalcPriceWithDiscount(int(product.Price), uint(product.Discount))
		if promo != nil && (promo.AvailableCategoryID == nil || *promo.AvailableCategoryID == product.CategoryID) {
			unitPrice = common.CalcPriceWithDiscount(unitPrice, uint(promo.Discount))
		}

		insertOrderItemQuery := `
			INSERT INTO order_product (order_id, product_id, count, price)
			VALUES ($1, $2, $3, $4);
		`
		if _, err := tx.ExecContext(ctx, insertOrderItemQuery, orderID, it.ProductID, it.Count, unitPrice); err != nil {
			return 0, nil, fmt.Errorf("insert order_product: %w", err)
		}

	}

	clearBasketQuery := `
		DELETE FROM basket_product
		WHERE basket_id = (SELECT id FROM basket WHERE buyer_id = $1);
	`
	if _, err := tx.ExecContext(ctx, clearBasketQuery, buyerID); err != nil {
		return 0, nil, fmt.Errorf("clear basket: %w", err)
	}

	result, err := tx.ExecContext(ctx, `UPDATE stock_operation_journal SET decision = $1, order_id = $2, lease_until = NULL, updated_at = NOW() WHERE operation_id = $3 AND decision = $4`, decisionCommit, orderID, operationID, decisionPending)
	if err != nil {
		return 0, nil, fmt.Errorf("зафиксировать решение резервирования: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return 0, nil, fmt.Errorf("не удалось зафиксировать решение резервирования, изменено строк: %d: %v", count, err)
	}
	// SQL commit errors are ambiguous. The journal and order are reconciled together after restart.
	if err := tx.Commit(); err != nil {
		return 0, nil, fmt.Errorf("commit order tx (stock operation %s): %w", operationID, err)
	}

	return orderID, nil, nil
}

func (r *OrderRepoPostgres) insertStockJournal(ctx context.Context, operationID string, requestItems []byte) error {
	ctx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin stock journal tx: %w", err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO stock_operation_journal(operation_id, request_items, decision, lease_until) VALUES ($1, $2, $3, NOW() + INTERVAL '30 seconds')`, operationID, requestItems, decisionPending); err != nil {
		return fmt.Errorf("записать журнал резервирования: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit stock journal tx: %w", err)
	}
	return nil
}

func (r *OrderRepoPostgres) StartReconciler(ctx context.Context, logger *zap.Logger) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			if err := r.reconcileOnce(ctx); err != nil && ctx.Err() == nil {
				logger.Error("ошибка восстановления резервирования", zap.Error(err))
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (r *OrderRepoPostgres) reconcileOnce(ctx context.Context) error {
	operation, err := r.claimStockOperation(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	var response *stock.OperationResponse
	if operation.Decision == decisionCommit {
		response, err = r.stockClient.Commit(callCtx, &stock.OperationRequest{OperationID: operation.OperationID})
	} else {
		response, err = r.stockClient.Cancel(callCtx, &stock.OperationRequest{OperationID: operation.OperationID})
	}
	cancel()
	if err != nil {
		return errors.Join(fmt.Errorf("операция %s, решение %s: %w", operation.OperationID, operation.Decision, err), r.releaseStockLease(ctx, operation, "", true))
	}
	expected := "cancelled"
	if operation.Decision == decisionCommit {
		expected = "committed"
	}
	if response == nil || response.Status != expected {
		return errors.Join(fmt.Errorf("неожиданный ответ stock для операции %s, решение %s: %+v", operation.OperationID, operation.Decision, response), r.releaseStockLease(ctx, operation, "", true))
	}
	return r.releaseStockLease(ctx, operation, response.Status, false)
}

func (r *OrderRepoPostgres) claimStockOperation(ctx context.Context) (stockOperation, error) {
	ctx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return stockOperation{}, err
	}
	defer tx.Rollback()
	var operation stockOperation
	err = tx.QueryRowContext(ctx, `SELECT operation_id, decision FROM stock_operation_journal WHERE (decision = 'pending' OR (decision = 'commit' AND stock_status IS DISTINCT FROM 'committed') OR (decision = 'cancel' AND stock_status IS DISTINCT FROM 'cancelled')) AND next_attempt_at <= NOW() AND (lease_until IS NULL OR lease_until < NOW()) ORDER BY next_attempt_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&operation.OperationID, &operation.Decision)
	if errors.Is(err, sql.ErrNoRows) {
		return stockOperation{}, err
	}
	if err != nil {
		return stockOperation{}, err
	}
	if operation.Decision == decisionPending {
		var orderID int64
		err = tx.QueryRowContext(ctx, `SELECT id FROM "order" WHERE stock_operation_id = $1`, operation.OperationID).Scan(&orderID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return stockOperation{}, err
		}
		if err == nil {
			operation.Decision = decisionCommit
			if _, err = tx.ExecContext(ctx, `UPDATE stock_operation_journal SET order_id = $2 WHERE operation_id = $1`, operation.OperationID, orderID); err != nil {
				return stockOperation{}, err
			}
		} else {
			operation.Decision = decisionCancel
		}
	}
	if err = tx.QueryRowContext(ctx, `UPDATE stock_operation_journal SET decision = $2, lease_until = NOW() + INTERVAL '30 seconds', attempts = attempts + 1, updated_at = NOW() WHERE operation_id = $1 RETURNING attempts`, operation.OperationID, operation.Decision).Scan(&operation.Attempt); err != nil {
		return stockOperation{}, err
	}
	if err = tx.Commit(); err != nil {
		return stockOperation{}, err
	}
	return operation, nil
}

func (r *OrderRepoPostgres) releaseStockLease(ctx context.Context, operation stockOperation, status string, failed bool) error {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	var err error
	if failed {
		_, err = r.db.ExecContext(dbCtx, `UPDATE stock_operation_journal SET lease_until = NULL, next_attempt_at = NOW() + LEAST(INTERVAL '5 minutes', INTERVAL '2 seconds' * (attempts + 1)), updated_at = NOW() WHERE operation_id = $1 AND decision = $2 AND attempts = $3`, operation.OperationID, operation.Decision, operation.Attempt)
	} else {
		_, err = r.db.ExecContext(dbCtx, `UPDATE stock_operation_journal SET stock_status = $1, lease_until = NULL, next_attempt_at = NOW(), updated_at = NOW() WHERE operation_id = $2 AND decision = $3 AND attempts = $4`, status, operation.OperationID, operation.Decision, operation.Attempt)
	}
	return err
}

func (repo *OrderRepoPostgres) SelectByProductIDAndBuyerID(productID int64, buyerID int64) ([]domain.Order, error) {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	query := `
		SELECT o.id, o.buyer_id, o.order_status_id, o.promocode_id,
		       o.pickup_point_id, o.created_at, o.updated_at
		FROM "order" o
		WHERE o.buyer_id = $2 AND EXISTS (
			SELECT 1 FROM order_product op
			WHERE op.order_id = o.id AND op.product_id = $1
		);
	`
	rows, err := repo.db.QueryContext(dbCtx, query, productID, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		var order domain.Order
		if err := rows.Scan(&order.ID, &order.BuyerID, &order.OrderStatusID, &order.PromocodeID,
			&order.PickupPointID, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepoPostgres) SelectProductSales(ctx context.Context) ([]orderContract.ProductSales, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	query := `
		SELECT op.product_id, SUM(op.count)
		FROM order_product op
		JOIN "order" o ON o.id = op.order_id
		WHERE o.order_status_id = 4
		GROUP BY op.product_id
		ORDER BY op.product_id;
	`
	rows, err := r.db.QueryContext(dbCtx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]orderContract.ProductSales, 0)
	for rows.Next() {
		var productSales orderContract.ProductSales
		if err := rows.Scan(&productSales.ProductID, &productSales.Count); err != nil {
			return nil, err
		}
		sales = append(sales, productSales)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return sales, nil
}
