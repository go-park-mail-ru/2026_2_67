package postgres

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/buyers/domain"
)

func newBuyerRepoTest(t *testing.T) (*BuyerRepoPostgres, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	return NewBuyerRepo(db), mock
}

func TestBuyerRepoExistsAndSelect(t *testing.T) {
	repo, mock := newBuyerRepoTest(t)
	mock.ExpectQuery("SELECT EXISTS (SELECT 1 FROM auth.buyer WHERE user_id = $1)").WithArgs(int64(3)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	got, err := repo.Exists(context.Background(), 3)
	if err != nil || !got {
		t.Fatalf("Exists() = %v, %v", got, err)
	}
	mock.ExpectQuery("SELECT EXISTS (SELECT 1 FROM auth.buyer WHERE user_id = $1)").WithArgs(int64(4)).WillReturnError(sql.ErrConnDone)
	if _, err = repo.Exists(context.Background(), 4); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("Exists() error = %v", err)
	}

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	surname, patronymic, description := "Doe", "Jr", "about"
	query := `SELECT u.id, u.email, u.password_hash, u.created_at, u.updated_at,
		buyer.name, buyer.surname, buyer.patronymic, buyer.birth_date,
		buyer.description, buyer.avatar_url, buyer.telephone, buyer.created_at, buyer.updated_at
		FROM auth.buyer LEFT JOIN auth."user" AS u ON buyer.user_id = u.id WHERE u.id = $1`
	mock.ExpectQuery(query).WithArgs(int64(3)).WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password_hash", "created_at", "updated_at", "name", "surname", "patronymic", "birth_date", "description", "avatar_url", "telephone", "buyer_created", "buyer_updated"}).AddRow(3, "a@b.test", "hash", now, now, "Alice", surname, patronymic, now, description, nil, nil, now, now))
	buyer, user, err := repo.SelectByUserIDWithUser(context.Background(), 3)
	wantBuyer := domain.Buyer{UserID: 3, Name: "Alice", Surname: &surname, Patronymic: &patronymic, BirthDate: &now, Description: &description, CreatedAt: now, UpdatedAt: now}
	wantUser := authDomain.User{UserID: 3, Email: "a@b.test", PasswordHash: "hash", CreatedAt: now, UpdatedAt: now}
	if err != nil || !reflect.DeepEqual(buyer, wantBuyer) || !reflect.DeepEqual(user, wantUser) {
		t.Fatalf("SelectByUserIDWithUser() = %#v, %#v, %v", buyer, user, err)
	}
	mock.ExpectQuery(query).WithArgs(int64(9)).WillReturnError(sql.ErrNoRows)
	_, _, err = repo.SelectByUserIDWithUser(context.Background(), 9)
	if !errors.Is(err, authDomain.ErrUserIDNotFound) {
		t.Fatalf("not found error = %v", err)
	}
}

func TestBuyerRepoInsertAndUpdateTransactions(t *testing.T) {
	repo, mock := newBuyerRepoTest(t)
	mock.ExpectBegin()
	tx, err := repo.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), authDomain.ContextTxKey, tx)
	buyer := domain.Buyer{UserID: 3, Name: "Alice"}
	insert := "INSERT INTO auth.buyer (user_id, name, surname, birth_date, description, avatar_url, telephone) VALUES ($1, $2, $3, $4, $5, $6, $7);"
	mock.ExpectExec(insert).WithArgs(int64(3), "Alice", nil, nil, nil, nil, nil).WillReturnResult(sqlmock.NewResult(0, 1))
	if err = repo.InsertTx(ctx, buyer); err != nil {
		t.Fatal(err)
	}
	update := `UPDATE auth.buyer SET name = $1, surname = $2, patronymic = $3, birth_date = $4,
		description = $5, avatar_url = $6, telephone = $7 WHERE user_id = $8`
	surname := "Doe"
	buyer.Surname = &surname
	mock.ExpectExec(update).WithArgs("Alice", &surname, nil, nil, nil, nil, nil, int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err = repo.UpdateTx(ctx, buyer); err != nil {
		t.Fatal(err)
	}
	mock.ExpectRollback()
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err = repo.InsertTx(context.Background(), buyer); err == nil {
		t.Fatal("InsertTx() with no transaction returned nil error")
	}
}
