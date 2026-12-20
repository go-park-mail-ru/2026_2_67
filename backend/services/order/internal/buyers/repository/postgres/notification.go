package postgres

import (
	"context"
	"database/sql"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

type NotificationRepoPostgres struct{ db *sql.DB }

func NewNotificationRepo(db *sql.DB) *NotificationRepoPostgres {
	return &NotificationRepoPostgres{db: db}
}

func (r *NotificationRepoPostgres) List(ctx context.Context, buyerID, before int64, limit int, unreadOnly bool) ([]domain.Notification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT n.id, n.order_id, n.order_status_id, s.status, n.is_read, n.created_at
		FROM order_notification n
		JOIN "order" o ON o.id = n.order_id
		JOIN order_status s ON s.id = n.order_status_id
		WHERE o.buyer_id = $1 AND n.deleted_at IS NULL AND ($2 = 0 OR n.id < $2) AND (NOT $3 OR NOT n.is_read)
		ORDER BY n.id DESC LIMIT $4`, buyerID, before, unreadOnly, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Notification, 0, limit)
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.OrderID, &n.StatusID, &n.Status, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

func (r *NotificationRepoPostgres) UnreadCount(ctx context.Context, buyerID int64) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT count(*) FROM order_notification n JOIN "order" o ON o.id = n.order_id
		WHERE o.buyer_id = $1 AND n.deleted_at IS NULL AND NOT n.is_read`, buyerID).Scan(&count)
	return count, err
}

func (r *NotificationRepoPostgres) Read(ctx context.Context, buyerID, id int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE order_notification n SET is_read = TRUE FROM "order" o
		WHERE o.id = n.order_id AND o.buyer_id = $1 AND n.deleted_at IS NULL AND n.id = $2`, buyerID, id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return domain.ErrNotificationNotFound
	}
	return err
}

func (r *NotificationRepoPostgres) ReadAll(ctx context.Context, buyerID int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE order_notification n SET is_read = TRUE FROM "order" o
		WHERE o.id = n.order_id AND o.buyer_id = $1 AND n.deleted_at IS NULL AND NOT n.is_read`, buyerID)
	return err
}

func (r *NotificationRepoPostgres) SetDeleted(ctx context.Context, buyerID, id int64, deleted bool) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE order_notification n
		SET deleted_at = CASE WHEN $3 THEN COALESCE(n.deleted_at, now()) ELSE NULL END
		FROM "order" o WHERE o.id = n.order_id AND o.buyer_id = $1 AND n.id = $2`, buyerID, id, deleted)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return domain.ErrNotificationNotFound
	}
	return err
}

func (r *NotificationRepoPostgres) Clear(ctx context.Context, buyerID int64, readOnly bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE order_notification n SET deleted_at = now() FROM "order" o
		WHERE o.id = n.order_id AND o.buyer_id = $1 AND n.deleted_at IS NULL AND (NOT $2 OR n.is_read)`, buyerID, readOnly)
	return err
}
