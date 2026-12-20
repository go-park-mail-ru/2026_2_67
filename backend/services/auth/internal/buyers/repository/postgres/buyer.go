package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go.uber.org/zap"
	"time"
	"vibe_market/backend/services/auth/internal/common"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/buyers/domain"
)

type BuyerRepoPostgres struct{ db *sql.DB }

func NewBuyerRepo(db *sql.DB) *BuyerRepoPostgres {
	return &BuyerRepoPostgres{db: db}
}

func (r *BuyerRepoPostgres) Exists(ctx context.Context, buyerID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM auth.buyer WHERE user_id = $1)", buyerID).Scan(&exists)
	return exists, err
}

func (r *BuyerRepoPostgres) SelectByUserIDWithUser(ctx context.Context, userID int64) (domain.Buyer, authDomain.User, error) {
	started := time.Now()
	row := r.db.QueryRowContext(ctx, `SELECT u.id, u.email, u.password_hash, u.created_at, u.updated_at,
		buyer.name, buyer.surname, buyer.patronymic, buyer.birth_date,
		buyer.description, buyer.avatar_url, buyer.telephone, buyer.created_at, buyer.updated_at
		FROM auth.buyer LEFT JOIN auth."user" AS u ON buyer.user_id = u.id WHERE u.id = $1`, userID)
	var buyer domain.Buyer
	var user authDomain.User
	err := row.Scan(&user.UserID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
		&buyer.Name, &buyer.Surname, &buyer.Patronymic, &buyer.BirthDate, &buyer.Description,
		&buyer.AvatarURL, &buyer.Telephone, &buyer.CreatedAt, &buyer.UpdatedAt)
	if logger, ok := ctx.Value(common.LoggerContextKey).(*zap.Logger); ok {
		result := "ok"
		if err != nil {
			result = "error"
		}
		logger.Info("db", zap.String("operation", "buyer.select_profile"), zap.Duration("duration", time.Since(started)), zap.String("result", result))
	}
	if errors.Is(err, sql.ErrNoRows) {
		return buyer, user, authDomain.ErrUserIDNotFound
	}
	buyer.UserID = user.UserID
	return buyer, user, err
}

func (r *BuyerRepoPostgres) UpdateTx(ctx context.Context, buyer domain.Buyer) error {
	tx, ok := ctx.Value(authDomain.ContextTxKey).(*sql.Tx)
	if !ok {
		return fmt.Errorf("'%s': %s", authDomain.ContextTxKey, authDomain.ErrContextKey.Error())
	}
	_, err := tx.Exec(`UPDATE auth.buyer SET name = $1, surname = $2, patronymic = $3, birth_date = $4,
		description = $5, avatar_url = $6, telephone = $7 WHERE user_id = $8`,
		buyer.Name, buyer.Surname, buyer.Patronymic, buyer.BirthDate, buyer.Description,
		buyer.AvatarURL, buyer.Telephone, buyer.UserID)
	return err
}

func (r *BuyerRepoPostgres) InsertTx(ctx context.Context, buyer domain.Buyer) error {
	tx, ok := ctx.Value(authDomain.ContextTxKey).(*sql.Tx)
	if !ok {
		return fmt.Errorf("'%s': %s", authDomain.ContextTxKey, authDomain.ErrContextKey.Error())
	}
	_, err := tx.Exec(
		"INSERT INTO auth.buyer (user_id, name, surname, birth_date, description, avatar_url, telephone) VALUES ($1, $2, $3, $4, $5, $6, $7);",
		buyer.UserID, buyer.Name, nil, nil, nil, nil, nil,
	)
	return err
}
