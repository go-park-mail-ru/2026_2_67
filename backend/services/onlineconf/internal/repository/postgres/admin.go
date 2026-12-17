package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"vibe_market/backend/pkg/database"
	"vibe_market/backend/services/onlineconf/internal/domain"
)

type AdminRepoPostgres struct {
	db *sql.DB
}

func NewAdminRepo(db *sql.DB) *AdminRepoPostgres {
	return &AdminRepoPostgres{db: db}
}

func (r *AdminRepoPostgres) GetByUserID(userID int64) (domain.Admin, error) {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	const query = `
		SELECT user_id, role, created_at
		FROM onlineconf.oc_admin
		WHERE user_id = $1;
	`

	var admin domain.Admin
	err := r.db.QueryRowContext(dbCtx, query, userID).Scan(&admin.UserID, &admin.Role, &admin.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Admin{}, domain.ErrAdminForbidden
		}
		return domain.Admin{}, fmt.Errorf("select oc_admin by user_id: %w", err)
	}

	return admin, nil
}
