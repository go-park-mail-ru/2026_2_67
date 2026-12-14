package postgres

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/onlineconf/internal/domain"
)

func TestAdminRepoGetByUserID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewAdminRepo(db)
	query := `SELECT user_id, role, created_at FROM onlineconf\.oc_admin WHERE user_id = \$1;`
	now := time.Now()
	want := domain.Admin{UserID: 42, Role: domain.AdminRoleAdmin, CreatedAt: now}
	mock.ExpectQuery(query).WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "role", "created_at"}).AddRow(42, domain.AdminRoleAdmin, now))
	got, err := r.GetByUserID(42)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	mock.ExpectQuery(query).WithArgs(int64(43)).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetByUserID(43); !errors.Is(err, domain.ErrAdminForbidden) {
		t.Fatalf("not found: %v", err)
	}
	boom := errors.New("database failure")
	mock.ExpectQuery(query).WithArgs(int64(44)).WillReturnError(boom)
	if _, err := r.GetByUserID(44); !errors.Is(err, boom) {
		t.Fatalf("database error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
