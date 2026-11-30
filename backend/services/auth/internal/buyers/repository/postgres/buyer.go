package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/buyers/domain"
)

type BuyerRepoPostgres struct{ db *sql.DB }

func NewBuyerRepo(db *sql.DB) *BuyerRepoPostgres {
	return &BuyerRepoPostgres{db: db}
}

func (r *BuyerRepoPostgres) SelectByUserIDWithUser(userID int64) (domain.Buyer, authDomain.User, error) {
	row := r.db.QueryRow(`SELECT "user".id, "user".email, "user".password_hash, "user".created_at, "user".updated_at,
		buyer.name, buyer.surname, buyer.patronymic, buyer.birth_date,
		buyer.description, buyer.avatar_url, buyer.telephone, buyer.created_at, buyer.updated_at
		FROM buyer LEFT JOIN "user" ON buyer.user_id = "user".id WHERE "user".id = $1`, userID)
	var buyer domain.Buyer
	var user authDomain.User
	err := row.Scan(&user.UserID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
		&buyer.Name, &buyer.Surname, &buyer.Patronymic, &buyer.BirthDate, &buyer.Description,
		&buyer.AvatarURL, &buyer.Telephone, &buyer.CreatedAt, &buyer.UpdatedAt)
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
	_, err := tx.Exec(`UPDATE buyer SET name = $1, surname = $2, patronymic = $3, birth_date = $4,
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
		"INSERT INTO buyer (user_id, name, surname, birth_date, description, avatar_url, telephone) VALUES ($1, $2, $3, $4, $5, $6, $7);",
		buyer.UserID, buyer.Name, nil, nil, nil, nil, nil,
	)
	return err
}
