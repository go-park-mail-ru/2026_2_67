package postgres

import (
	"context"
	"encoding/json"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

func (r *ProductRepoPostgres) Recommendations(ctx context.Context, params domain.RecommendationsParams, signals domain.RecommendationSignals) ([]domain.RecommendationProduct, error) {
	if params.ProductID > 0 {
		var exists bool
		err := r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM product WHERE id=$1)", params.ProductID).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.ErrProductIDNotFound
		}
	}
	rows, err := r.db.QueryContext(ctx, `
		WITH anchor AS (
			SELECT id, name, category_id, discounted_price FROM product WHERE id = $2
		), scores AS (
			SELECT * FROM unnest($3::bigint[], $4::bigint[]) AS score(product_id, frequency)
		), history AS (
			SELECT category_id, count(*) AS frequency FROM product WHERE id = ANY($5::bigint[]) GROUP BY category_id
		), ranked AS (
			SELECT p.id, coalesce(scores.frequency,0) AS sales,
				coalesce(history.frequency,0) AS affinity,
				coalesce(reviews.rating,0)::double precision AS rating,
				coalesce(reviews.review_count,0) AS review_count,
				CASE WHEN $1 = 'similar' THEN similarity(lower(p.name), lower(a.name)) ELSE 0 END AS name_score,
				CASE WHEN $1 = 'similar' THEN abs(p.discounted_price::bigint - a.discounted_price) ELSE 0 END AS price_distance
			FROM product p
			LEFT JOIN anchor a ON true
			LEFT JOIN scores ON scores.product_id = p.id
			LEFT JOIN history ON history.category_id = p.category_id
			LEFT JOIN LATERAL (
				SELECT avg(pr.rating) AS rating, count(pr.review) AS review_count
				FROM product_review pr WHERE pr.product_id = p.id
			) reviews ON true
			WHERE p.available_count > 0 AND p.id <> $2
				AND ($1 <> 'similar' OR p.category_id = a.category_id)
				AND ($1 <> 'together' OR scores.frequency > 0)
		), page AS (
			SELECT * FROM ranked
			ORDER BY affinity DESC, sales DESC, name_score DESC, price_distance, rating DESC, id DESC
			LIMIT $6 OFFSET $7
		)
		SELECT p.id, p.name, p.price, p.discount, p.available_count, s.user_id, s.name,
			coalesce(s.avatar_url,''), page.rating, page.review_count,
			COALESCE((SELECT json_agg(pp.picture_url ORDER BY pp.id) FROM product_picture pp WHERE pp.product_id = p.id), '[]'::json)
		FROM page JOIN product p ON p.id = page.id JOIN seller s ON s.user_id = p.seller_id
		ORDER BY page.affinity DESC, page.sales DESC, page.name_score DESC, page.price_distance, page.rating DESC, page.id DESC
	`, params.Kind, params.ProductID, signals.Products, signals.Counts, signals.History, params.Limit, params.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.RecommendationProduct, 0, params.Limit)
	for rows.Next() {
		var p domain.RecommendationProduct
		var pictures []byte
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Discount, &p.AvailableCount, &p.SellerID, &p.SellerName, &p.SellerAvatarURL, &p.Rating, &p.ReviewsCount, &pictures); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(pictures, &p.PictureURLs); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
