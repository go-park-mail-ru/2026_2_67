package postgres

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"

	"vibe_market/backend/services/auth/internal/auth/domain"
)

const (
	insertUserQuery        = `INSERT INTO auth."user" (email, password_hash) VALUES ($1, $2) RETURNING id, email, password_hash, created_at, updated_at;`
	selectUserByEmailQuery = `SELECT id, email, password_hash, created_at, updated_at FROM auth."user" WHERE email = $1;`
	selectUserByIDQuery    = `SELECT id, email, password_hash, created_at, updated_at FROM auth."user" WHERE id = $1;`
)

func newUserRepoTest(t *testing.T) (*UserRepoPostgres, sqlmock.Sqlmock) {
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
	return NewUserRepo(db), mock
}

func userRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "email", "password_hash", "created_at", "updated_at"})
}

func TestUserRepoInsertAndTransaction(t *testing.T) {
	repo, mock := newUserRepoTest(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectBegin()
	ctx, err := repo.BeginTx()
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(insertUserQuery).WithArgs("a@b.test", "hash").WillReturnRows(userRows().AddRow(7, "a@b.test", "hash", now, now))
	got, err := repo.InsertTx(ctx, "a@b.test", "hash")
	want := domain.User{UserID: 7, Email: "a@b.test", PasswordHash: "hash", CreatedAt: now, UpdatedAt: now}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("InsertTx() = %#v, %v; want %#v, nil", got, err, want)
	}
	mock.ExpectCommit()
	repo.CommitTx(ctx)
}

func TestUserRepoInsertErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "duplicate email", err: &pgconn.PgError{Code: "23505"}, want: domain.ErrEmailAlreadyExists},
		{name: "database error", err: sql.ErrConnDone, want: sql.ErrConnDone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := newUserRepoTest(t)
			mock.ExpectBegin()
			ctx, err := repo.BeginTx()
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectQuery(insertUserQuery).WithArgs("a@b.test", "hash").WillReturnError(tt.err)
			_, err = repo.InsertTx(ctx, "a@b.test", "hash")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			mock.ExpectRollback()
			repo.RollbackTx(ctx)
		})
	}
}

func TestUserRepoSelectMethods(t *testing.T) {
	repo, mock := newUserRepoTest(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	want := domain.User{UserID: 7, Email: "a@b.test", PasswordHash: "hash", CreatedAt: now, UpdatedAt: now}
	mock.ExpectQuery(selectUserByEmailQuery).WithArgs("a@b.test").WillReturnRows(userRows().AddRow(7, "a@b.test", "hash", now, now))
	got, err := repo.SelectByEmail("a@b.test")
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("SelectByEmail() = %#v, %v; want %#v, nil", got, err, want)
	}
	mock.ExpectQuery(selectUserByIDQuery).WithArgs(int64(7)).WillReturnRows(userRows().AddRow(7, "a@b.test", "hash", now, now))
	got, err = repo.SelectByUserID(7)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("SelectByUserID() = %#v, %v; want %#v, nil", got, err, want)
	}
}

func TestUserRepoSelectNotFoundAndUpdate(t *testing.T) {
	repo, mock := newUserRepoTest(t)
	mock.ExpectQuery(selectUserByEmailQuery).WithArgs("missing").WillReturnRows(userRows())
	_, err := repo.SelectByEmail("missing")
	if !errors.Is(err, domain.ErrEmailNotFound) {
		t.Fatalf("SelectByEmail() error = %v, want %v", err, domain.ErrEmailNotFound)
	}
	mock.ExpectQuery(selectUserByIDQuery).WithArgs(int64(9)).WillReturnRows(userRows())
	_, err = repo.SelectByUserID(9)
	if !errors.Is(err, domain.ErrUserIDNotFound) {
		t.Fatalf("SelectByUserID() error = %v, want %v", err, domain.ErrUserIDNotFound)
	}
	mock.ExpectExec(`UPDATE auth."user" SET password_hash = $1 WHERE id = $2;`).WithArgs("new", int64(7)).WillReturnResult(sqlmock.NewResult(0, 0))
	if err = repo.UpdatePasswordByUserID(7, "new"); !errors.Is(err, domain.ErrUserIDNotFound) {
		t.Fatalf("UpdatePasswordByUserID() error = %v, want %v", err, domain.ErrUserIDNotFound)
	}
	mock.ExpectExec(`UPDATE auth."user" SET password_hash = $1 WHERE id = $2;`).WithArgs("new", int64(7)).WillReturnError(sql.ErrConnDone)
	if err = repo.UpdatePasswordByUserID(7, "new"); !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("UpdatePasswordByUserID() error = %v, want %v", err, sql.ErrConnDone)
	}
	if _, err = repo.InsertTx(context.Background(), "a", "b"); err == nil {
		t.Fatal("InsertTx() with no transaction returned nil error")
	}
}

func TestUserRepoUpdateEmailTx(t *testing.T) {
	repo, mock := newUserRepoTest(t)
	mock.ExpectBegin()
	ctx, err := repo.BeginTx()
	if err != nil {
		t.Fatal(err)
	}
	query := `UPDATE auth."user" SET email = $1 WHERE id = $2`
	mock.ExpectExec(query).WithArgs("new@b.test", int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err = repo.UpdateEmailByUserIDTx(ctx, "new@b.test", 7); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(query).WithArgs("taken@b.test", int64(7)).WillReturnError(&pgconn.PgError{Code: "23505"})
	if err = repo.UpdateEmailByUserIDTx(ctx, "taken@b.test", 7); !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("UpdateEmailByUserIDTx() error = %v, want %v", err, domain.ErrEmailAlreadyExists)
	}
	mock.ExpectRollback()
	repo.RollbackTx(ctx)
}
