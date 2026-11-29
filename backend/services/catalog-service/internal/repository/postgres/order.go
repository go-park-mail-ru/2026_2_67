package postgres

import (
	"database/sql"
	"vibe_market/backend/services/catalog-service/internal/ordersclient"
)

type OrderRepoPostgres struct{ db *sql.DB }

func NewOrderRepo(db *sql.DB) *OrderRepoPostgres { return &OrderRepoPostgres{db: db} }

func (r *OrderRepoPostgres) SelectByProductIDAndBuyerID(productID int64, buyerID int64) ([]ordersclient.Order, error) {
	rows, err := r.db.Query(`SELECT o.order_status_id FROM "order" o WHERE o.buyer_id = $2 AND EXISTS (SELECT 1 FROM order_product op WHERE op.order_id = o.id AND op.product_id = $1);`, productID, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := make([]ordersclient.Order, 0)
	for rows.Next() {
		var order ordersclient.Order
		if err := rows.Scan(&order.OrderStatusID); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}
