package postgres

import (
	"context"
	"database/sql"
	"vibe_market/backend/services/catalog/internal/promocodes/domain"
)

type PromocodeRepoPostgres struct{ db *sql.DB }

func NewPromocodeRepo(db *sql.DB) *PromocodeRepoPostgres { return &PromocodeRepoPostgres{db: db} }

func (r *PromocodeRepoPostgres) Public(ctx context.Context) ([]domain.Promocode, error) {
	rows, err := r.db.QueryContext(ctx, `
			SELECT p.code, p.discount, COALESCE(c.category, ''), p.end_datetime
			FROM promocode p LEFT JOIN category c ON c.id=p.available_category_id
			WHERE p.is_public AND now() BETWEEN p.start_datetime AND p.end_datetime
			ORDER BY p.end_datetime, p.id LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.Promocode, 0)
	for rows.Next() {
		var item domain.Promocode
		if err := rows.Scan(&item.Code, &item.Discount, &item.Category, &item.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
