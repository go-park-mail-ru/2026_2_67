package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"vibe_market/backend/internal/common"
	"vibe_market/backend/internal/orders/domain"
)

type OrderRepoPostgres struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepoPostgres {
	return &OrderRepoPostgres{db: db}
}

func (r *OrderRepoPostgres) SetStatus(ctx context.Context, buyerID, orderID, statusID int64) error {
	query := `
		UPDATE "order"
		SET order_status_id = $2, updated_at = NOW()
		WHERE id = $1 AND buyer_id = $3 AND EXISTS (SELECT 1 FROM order_status WHERE id = $2);`
	result, err := r.db.ExecContext(ctx, query, orderID, statusID, buyerID)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated order status rows: %w", err)
	}
	if rowsAffected > 0 {
		return nil
	}

	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM "order" WHERE id = $1)`, orderID).Scan(&exists); err != nil {
		return fmt.Errorf("check order existence: %w", err)
	}
	if !exists {
		return domain.ErrOrderNotFound
	}
	var ownsOrder bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM "order" WHERE id = $1 AND buyer_id = $2)`, orderID, buyerID).Scan(&ownsOrder); err != nil {
		return fmt.Errorf("check order ownership: %w", err)
	}
	if !ownsOrder {
		return domain.ErrOrderForbidden
	}
	return domain.ErrOrderStatusNotFound
}

type basketItemInternal struct {
	ProductID      int64
	Count          int
	Name           string
	Price          int
	Discount       int
	AvailableCount int
	SellerName     string
	CategoryID     int64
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
) (int64, []domain.ProductBasketError, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	queryItems := `
		SELECT 
			bp.product_id,
			bp.count,
			p.name,
			p.price,
			p.discount,
			p.available_count,
			s.name,
			p.category_id
		FROM basket b
		JOIN basket_product bp ON bp.basket_id = b.id
		JOIN product p ON p.id = bp.product_id
		JOIN seller s ON s.user_id = p.seller_id
		WHERE b.buyer_id = $1
		FOR UPDATE OF p;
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
			&it.Name,
			&it.Price,
			&it.Discount,
			&it.AvailableCount,
			&it.SellerName,
			&it.CategoryID,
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

	stockErrors := make([]domain.ProductBasketError, 0)
	for _, it := range items {
		if it.Count > it.AvailableCount {
			stockErrors = append(stockErrors, domain.ProductBasketError{
				ProductID:  it.ProductID,
				Name:       it.Name,
				Seller:     it.SellerName,
				ErrMessage: "товары закончились или их недостаточно на складе",
			})
		}
	}

	if len(stockErrors) > 0 {
		return 0, stockErrors, domain.ErrOrderStockInsufficient
	}

	var selectedPickupPointID int64
	pickupQuery := `
		SELECT user_id
		FROM pickup_point
		WHERE user_id = $1
		FOR KEY SHARE;
	`
	err = tx.QueryRowContext(ctx, pickupQuery, pickupPointID).Scan(&selectedPickupPointID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil, domain.ErrPickupPointInvalid
		}
		return 0, nil, fmt.Errorf("check pickup point: %w", err)
	}

	var promoID *int64
	var promoCatID sql.NullInt64
	var promoDiscount int

	cleanPromo := strings.TrimSpace(promoCode)
	if cleanPromo != "" {
		var pid int64
		promoQuery := `
			SELECT id, available_category_id, discount
			FROM promocode
			WHERE UPPER(code) = UPPER($1) AND NOW() BETWEEN start_datetime AND end_datetime;
		`
		err = tx.QueryRowContext(ctx, promoQuery, cleanPromo).Scan(&pid, &promoCatID, &promoDiscount)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, nil, domain.ErrPromocodeInvalid
			}
			return 0, nil, fmt.Errorf("check promocode: %w", err)
		}
		promoID = &pid
	}

	if limits.MinAmount > 0 {
		totalKopecks := 0
		for _, it := range items {
			unitPrice := common.CalcPriceWithDiscount(it.Price, uint(it.Discount))
			if promoID != nil && (!promoCatID.Valid || promoCatID.Int64 == it.CategoryID) {
				unitPrice = common.CalcPriceWithDiscount(unitPrice, uint(promoDiscount))
			}
			totalKopecks += unitPrice * it.Count
		}
		if float64(totalKopecks)/100.0 < limits.MinAmount {
			return 0, nil, domain.ErrOrderMinAmountNotMet
		}
	}

	var orderID int64
	createOrderQuery := `
		INSERT INTO "order" (buyer_id, order_status_id, promocode_id, pickup_point_id)
		VALUES ($1, 1, $2, $3)
		RETURNING id;
	`
	err = tx.QueryRowContext(ctx, createOrderQuery, buyerID, promoID, pickupPointID).Scan(&orderID)
	if err != nil {
		return 0, nil, fmt.Errorf("insert order: %w", err)
	}

	for _, it := range items {
		unitPrice := common.CalcPriceWithDiscount(it.Price, uint(it.Discount))
		if promoID != nil && (!promoCatID.Valid || promoCatID.Int64 == it.CategoryID) {
			unitPrice = common.CalcPriceWithDiscount(unitPrice, uint(promoDiscount))
		}

		insertOrderItemQuery := `
			INSERT INTO order_product (order_id, product_id, count, price)
			VALUES ($1, $2, $3, $4);
		`
		if _, err := tx.ExecContext(ctx, insertOrderItemQuery, orderID, it.ProductID, it.Count, unitPrice); err != nil {
			return 0, nil, fmt.Errorf("insert order_product: %w", err)
		}

		decrementQuery := `
			UPDATE product
			SET available_count = available_count - $2, updated_at = NOW()
			WHERE id = $1;
		`
		if _, err := tx.ExecContext(ctx, decrementQuery, it.ProductID, it.Count); err != nil {
			return 0, nil, fmt.Errorf("decrement product stock: %w", err)
		}
	}

	clearBasketQuery := `
		DELETE FROM basket_product
		WHERE basket_id = (SELECT id FROM basket WHERE buyer_id = $1);
	`
	if _, err := tx.ExecContext(ctx, clearBasketQuery, buyerID); err != nil {
		return 0, nil, fmt.Errorf("clear basket: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, nil, fmt.Errorf("commit order tx: %w", err)
	}

	return orderID, nil, nil
}

func (repo *OrderRepoPostgres) SelectByProductIDAndBuyerID(productID int64, buyerID int64) ([]domain.Order, error) {
	query := `
		SELECT o.id, o.buyer_id, o.order_status_id, o.promocode_id,
		       o.pickup_point_id, o.created_at, o.updated_at
		FROM "order" o
		WHERE o.buyer_id = $2 AND EXISTS (
			SELECT 1 FROM order_product op
			WHERE op.order_id = o.id AND op.product_id = $1
		);
	`
	rows, err := repo.db.Query(query, productID, buyerID)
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
