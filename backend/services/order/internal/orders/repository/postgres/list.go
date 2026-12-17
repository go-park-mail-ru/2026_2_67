package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	"vibe_market/backend/services/order/internal/orders/domain"
)

const listOrdersQuery = `
 SELECT o.id, os.status, o.created_at, o.updated_at,
 o.pickup_point_id, o.promocode_id
 FROM "order" o
 JOIN order_status os ON os.id = o.order_status_id
	WHERE o.buyer_id = $1`

const listProductsQuery = `
 SELECT op.order_id, op.product_id, op.count, op.price
 FROM order_product op
 JOIN "order" o ON o.id = op.order_id
 WHERE o.buyer_id = $1
 ORDER BY op.order_id, op.id`

func (r *OrderRepoPostgres) Orders(ctx context.Context, buyerID int64, params domain.OrdersParams) (domain.OrderPage, error) {
	ctx, cancelDB := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDB()
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return domain.OrderPage{}, fmt.Errorf("begin list orders tx: %w", err)
	}
	defer tx.Rollback()

	orders := make([]domain.OrderView, 0)
	hasNextPage := false
	promocodeIDsByOrder := make(map[int64]int64)
	query, args := buildOrdersQuery(params, buyerID)
	err = readOrderRows(ctx, tx, query, args, func(rows *sql.Rows) error {
		o := domain.OrderView{
			Products: make([]domain.OrderProductView, 0),
		}
		var promocodeID sql.NullInt64
		if err := rows.Scan(&o.ID, &o.Status, &o.CreatedAt, &o.UpdatedAt,
			&o.PickupPoint.ID, &promocodeID); err != nil {
			return err
		}
		if promocodeID.Valid {
			promocodeIDsByOrder[o.ID] = promocodeID.Int64
		}
		orders = append(orders, o)
		return nil
	})
	if err != nil {
		return domain.OrderPage{}, fmt.Errorf("list orders: %w", err)
	}
	if len(orders) > 0 {
		orderViews := make(map[int64]*domain.OrderView, len(orders))
		for index := range orders {
			orderViews[orders[index].ID] = &orders[index]
		}
		err = readOrderRows(ctx, tx, listProductsQuery, []any{buyerID}, func(rows *sql.Rows) error {
			var orderID int64
			p := domain.OrderProductView{OrderProduct: domain.OrderProduct{}, PictureURLS: make([]string, 0)}
			if err := rows.Scan(&orderID, &p.ProductID, &p.Count, &p.Price); err != nil {
				return err
			}
			p.OrderID = orderID
			p.TotalPrice = int(p.Count) * p.Price
			o, ok := orderViews[orderID]
			if !ok {
				return nil
			}
			o.Products = append(o.Products, p)
			return nil
		})
		if err != nil {
			return domain.OrderPage{}, fmt.Errorf("list order products: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.OrderPage{}, fmt.Errorf("не удалось завершить чтение заказов: %w", err)
	}
	if len(orders) > 0 {
		pickupIDs, promoIDs, productIDs := []int64{}, []int64{}, []int64{}
		pickupsSeen, promosSeen, productsSeen := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
		for _, o := range orders {
			if !pickupsSeen[o.PickupPoint.ID] {
				pickupIDs = append(pickupIDs, o.PickupPoint.ID)
				pickupsSeen[o.PickupPoint.ID] = true
			}
			if id, ok := promocodeIDsByOrder[o.ID]; ok && !promosSeen[id] {
				promoIDs = append(promoIDs, id)
				promosSeen[id] = true
			}
			for _, p := range o.Products {
				if !productsSeen[p.ProductID] {
					productIDs = append(productIDs, p.ProductID)
					productsSeen[p.ProductID] = true
				}
			}
		}
		pickupResponse, err := r.pickupClient.GetPickupPointsByIDs(ctx, &auth.GetPickupPointsByIDsRequest{PickupPointIDs: pickupIDs})
		if err != nil {
			return domain.OrderPage{}, fmt.Errorf("не удалось получить пункты выдачи: %w", err)
		}
		if pickupResponse == nil {
			return domain.OrderPage{}, fmt.Errorf("Auth вернул пустой ответ пунктов выдачи")
		}
		pickups := make(map[int64]auth.PickupPoint, len(pickupResponse.PickupPoints))
		for _, p := range pickupResponse.PickupPoints {
			pickups[p.PickupPointID] = p
		}
		promos := map[int64]string{}
		if len(promoIDs) > 0 {
			response, err := r.catalogClient.GetPromocodes(ctx, &catalog.GetPromocodesRequest{PromocodeIDs: promoIDs})
			if err != nil {
				return domain.OrderPage{}, fmt.Errorf("не удалось получить промокоды: %w", err)
			}
			if response == nil {
				return domain.OrderPage{}, fmt.Errorf("Catalog вернул пустой ответ промокодов")
			}
			for _, p := range response.Promocodes {
				promos[p.ID] = p.Code
			}
		}
		products := map[int64]catalog.Product{}
		if len(productIDs) > 0 {
			response, err := r.catalogClient.GetProducts(ctx, &catalog.GetProductsRequest{ProductIDs: productIDs})
			if err != nil {
				return domain.OrderPage{}, fmt.Errorf("не удалось получить товары: %w", err)
			}
			if response == nil {
				return domain.OrderPage{}, fmt.Errorf("Catalog вернул пустой ответ товаров")
			}
			for _, p := range response.Products {
				products[p.ID] = p
			}
		}
		filteredOrders := orders[:0]
		for i := range orders {
			o := &orders[i]
			pickup, ok := pickups[o.PickupPoint.ID]
			if !ok {
				// The former INNER JOIN pickup_point removed orders with deleted pickups.
				continue
			}
			o.PickupPoint.Longitude, o.PickupPoint.Latitude = pickup.Longitude, pickup.Latitude
			o.PickupPoint.StartTime, o.PickupPoint.EndTime = parsePickupPointTime(pickup.StartTime), parsePickupPointTime(pickup.EndTime)
			if id, ok := promocodeIDsByOrder[o.ID]; ok {
				code, found := promos[id]
				if found {
					// Keep nil when the LEFT JOIN target was removed.
					o.Promocode = &code
				}
			}
			productsForOrder := o.Products[:0]
			for j := range o.Products {
				p := &o.Products[j]
				product, ok := products[p.ProductID]
				if !ok {
					// The former INNER JOIN product removed deleted order products.
					continue
				}
				p.Name, p.Description, p.Category = product.Name, product.Description, product.CategoryName
				p.Seller.UserID, p.Seller.Name, p.Seller.AvatarURL = product.SellerID, product.SellerName, product.SellerAvatarURL
				p.PictureURLS = append(p.PictureURLS, product.PictureURLs...)
				productsForOrder = append(productsForOrder, *p)
			}
			o.Products = productsForOrder
			filteredOrders = append(filteredOrders, *o)
		}
		orders = filteredOrders
		hasNextPage = uint(len(orders)) > params.Limit
		if hasNextPage {
			orders = orders[:params.Limit]
		}
	}
	for i := range orders {
		for j := range orders[i].Products {
			orders[i].TotalCount += orders[i].Products[j].Count
			orders[i].TotalPrice += orders[i].Products[j].TotalPrice
		}
	}
	page := domain.OrderPage{Orders: orders}
	if hasNextPage && len(orders) > 0 {
		last := orders[len(orders)-1]
		page.NextCursor = &domain.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}

func parsePickupPointTime(value string) time.Time {
	parsed, _ := time.Parse("15:04:05", value)
	if parsed.IsZero() {
		parsed, _ = time.Parse("15:04", value)
	}
	return parsed
}

func readOrderRows(ctx context.Context, tx *sql.Tx, query string, args []any, scan func(*sql.Rows) error) error {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows: %w", err)
	}
	return rows.Close()
}

func buildOrdersQuery(params domain.OrdersParams, buyerID int64) (string, []any) {
	query := listOrdersQuery
	args := []any{buyerID}
	argNumber := 2
	if params.Status != "" {
		query += fmt.Sprintf(" AND os.status = $%d", argNumber)
		args = append(args, params.Status)
		argNumber++
	}
	if params.Cursor != nil {
		operator := "<"
		if params.SortBy == domain.OrderSortByAscDate {
			operator = ">"
		}
		query += fmt.Sprintf(" AND (o.created_at, o.id) %s ($%d, $%d)", operator, argNumber, argNumber+1)
		args = append(args, params.Cursor.CreatedAt, params.Cursor.ID)
		argNumber += 2
	}
	direction := "DESC"
	if params.SortBy == domain.OrderSortByAscDate {
		direction = "ASC"
	}
	// Apply the page size after remote INNER JOIN equivalents are resolved.
	query += fmt.Sprintf(" ORDER BY o.created_at %s, o.id %s", direction, direction)
	return query, args
}
