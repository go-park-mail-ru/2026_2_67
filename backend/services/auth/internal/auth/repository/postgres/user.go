package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"vibe_market/backend/pkg/database"
	"vibe_market/backend/services/auth/internal/auth/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

type cancelTxKey struct{}

type UserRepoPostgres struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepoPostgres {
	return &UserRepoPostgres{db}
}

func (repo *UserRepoPostgres) BeginTx() (context.Context, error) {
	txCtx, cancel := database.Timeout(context.Background())
	tx, err := repo.db.BeginTx(txCtx, nil)
	if err != nil {
		cancel()
		return context.Background(), err
	}
	ctx := context.WithValue(txCtx, cancelTxKey{}, cancel)
	ctx = context.WithValue(ctx, domain.ContextTxKey, tx)
	return ctx, nil
}

func (repo *UserRepoPostgres) InsertTx(ctx context.Context, email string, passwordHash string) (domain.User, error) {
	tx, ok := ctx.Value(domain.ContextTxKey).(*sql.Tx)
	if !ok {
		return domain.User{}, fmt.Errorf("'%s': %s", domain.ContextTxKey, domain.ErrContextKey.Error())
	}
	row := tx.QueryRow(
		"INSERT INTO auth.\"user\" (email, password_hash) VALUES ($1, $2) RETURNING id, email, password_hash, created_at, updated_at;",
		email, passwordHash,
	)
	user := domain.User{}

	if row.Err() != nil {
		var pgErr *pgconn.PgError
		if errors.As(row.Err(), &pgErr) && pgErr.Code == "23505" {
			return user, domain.ErrEmailAlreadyExists
		}
		return user, row.Err()
	}

	err := row.Scan(&user.UserID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return user, err
	}
	return user, nil
}

func (repo *UserRepoPostgres) RollbackTx(ctx context.Context) {
	tx, ok := ctx.Value(domain.ContextTxKey).(*sql.Tx)
	if !ok {
		return
	}
	tx.Rollback()
	if cancel, ok := ctx.Value(cancelTxKey{}).(context.CancelFunc); ok {
		cancel()
	}
}

func (repo *UserRepoPostgres) CommitTx(ctx context.Context) error {
	tx, ok := ctx.Value(domain.ContextTxKey).(*sql.Tx)
	if !ok {
		return domain.ErrContextKey
	}
	err := tx.Commit()
	if cancel, ok := ctx.Value(cancelTxKey{}).(context.CancelFunc); ok {
		cancel()
	}
	return err
}

func (repo *UserRepoPostgres) SelectByEmail(email string) (domain.User, error) {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	row := repo.db.QueryRowContext(dbCtx,
		"SELECT id, email, password_hash, created_at, updated_at FROM auth.\"user\" WHERE email = $1;",
		email,
	)
	user := domain.User{}

	if row.Err() != nil {
		return user, row.Err()
	}

	err := row.Scan(&user.UserID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, domain.ErrEmailNotFound
		}
		return user, err
	}

	return user, nil
}

func (repo *UserRepoPostgres) SelectByUserID(userID int64) (domain.User, error) {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	row := repo.db.QueryRowContext(dbCtx, "SELECT id, email, password_hash, created_at, updated_at FROM auth.\"user\" WHERE id = $1;", userID)
	user := domain.User{}

	if row.Err() != nil {
		return user, row.Err()
	}

	err := row.Scan(&user.UserID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, domain.ErrUserIDNotFound
		}
		return user, err
	}
	return user, nil
}

func (repo *UserRepoPostgres) UpdateEmailByUserIDTx(ctx context.Context, email string, userID int64) error {
	tx, ok := ctx.Value(domain.ContextTxKey).(*sql.Tx)
	if !ok {
		return fmt.Errorf("'%s': %s", domain.ContextTxKey, domain.ErrContextKey.Error())
	}
	_, err := tx.Exec(`UPDATE auth."user" SET email = $1 WHERE id = $2`, email, userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrEmailAlreadyExists
		}
		return err
	}
	return nil
}

func (repo *UserRepoPostgres) UpdatePasswordByUserID(userID int64, passwordHash string) error {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	res, err := repo.db.ExecContext(dbCtx, `UPDATE auth."user" SET password_hash = $1 WHERE id = $2;`, passwordHash, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrUserIDNotFound
	}
	return nil
}
