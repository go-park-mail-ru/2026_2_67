package postgres

import (
	"context"
	"vibe_market/backend/contracts/order"
)

func (r *OrderRepoPostgres) RecommendationHistory(ctx context.Context, buyerID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH recent_orders AS (
			SELECT id FROM "order" WHERE buyer_id = $1 AND order_status_id <> 5 ORDER BY id DESC LIMIT 50
		), history AS (
			SELECT bp.product_id, bp.updated_at AS last_seen, 1 AS in_basket
			FROM basket b JOIN basket_product bp ON b.id = bp.basket_id WHERE b.buyer_id = $1
			UNION ALL
			SELECT op.product_id, op.created_at, 0
			FROM recent_orders o JOIN order_product op ON op.order_id = o.id
		)
		SELECT product_id FROM history GROUP BY product_id
		ORDER BY max(in_basket) DESC, max(last_seen) DESC, product_id DESC LIMIT 100`, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *OrderRepoPostgres) BoughtTogether(ctx context.Context, productID int64) ([]order.ProductSales, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT item.product_id, count(*) AS frequency
		FROM order_product anchor
		JOIN "order" o ON o.id = anchor.order_id AND o.order_status_id <> 5
		JOIN order_product item ON item.order_id = anchor.order_id
		WHERE anchor.product_id = $1 AND item.product_id <> $1
		GROUP BY item.product_id`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pairs []order.ProductSales
	for rows.Next() {
		var pair order.ProductSales
		if err := rows.Scan(&pair.ProductID, &pair.Count); err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, rows.Err()
}
