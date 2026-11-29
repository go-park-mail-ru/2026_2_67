package postgres

import (
	"context"
	"database/sql"
	"fmt"

	authDomain "vibe_market/backend/services/auth-service/internal/auth/domain"
	"vibe_market/backend/services/auth-service/internal/buyers/domain"
)

type BuyerRepoPostgres struct{}

func NewBuyerRepo() *BuyerRepoPostgres {
	return &BuyerRepoPostgres{}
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
