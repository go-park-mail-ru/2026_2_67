package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

func TestNotificationsListScopesBuyerAndPagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	created := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`WHERE o.buyer_id = \$1 AND n.deleted_at IS NULL AND \(\$2 = 0 OR n.id < \$2\) AND \(NOT \$3 OR NOT n.is_read\) ORDER BY n.id DESC LIMIT \$4`).WithArgs(int64(8), int64(16), true, 2).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "order_status_id", "status", "is_read", "created_at"}).AddRow(15, 41, 2, "В пути", false, created)).RowsWillBeClosed()
	repo := NewNotificationRepo(db)
	items, err := repo.List(context.Background(), 8, 16, 2, true)
	if err != nil || len(items) != 1 || items[0].ID != 15 || items[0].OrderID != 41 || items[0].IsRead || !items[0].CreatedAt.Equal(created) {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	mock.ExpectQuery(`WHERE o.buyer_id = \$1 AND n.deleted_at IS NULL AND NOT n.is_read`).WithArgs(int64(8)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	count, err := repo.UnreadCount(context.Background(), 8)
	if err != nil || count != 3 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationUpdatesCannotAffectOtherBuyers(t *testing.T) {
	failure := errors.New("ошибка БД")
	for _, operation := range []string{"read", "delete", "restore"} {
		for _, outcome := range []string{"updated", "not found", "database error", "result error"} {
			t.Run(operation+"/"+outcome, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				query := `WHERE o.id = n.order_id AND o.buyer_id = \$1 AND n.deleted_at IS NULL AND n.id = \$2`
				if operation != "read" {
					query = `FROM "order" o WHERE o.id = n.order_id AND o.buyer_id = \$1 AND n.id = \$2`
				}
				expected := mock.ExpectExec(query)
				if operation == "read" {
					expected.WithArgs(int64(8), int64(15))
				} else {
					expected.WithArgs(int64(8), int64(15), operation == "delete")
				}
				switch outcome {
				case "database error":
					expected.WillReturnError(failure)
				case "not found":
					expected.WillReturnResult(sqlmock.NewResult(0, 0))
				case "result error":
					expected.WillReturnResult(sqlmock.NewErrorResult(failure))
				default:
					expected.WillReturnResult(sqlmock.NewResult(0, 1))
				}
				repo := NewNotificationRepo(db)
				if operation == "read" {
					err = repo.Read(context.Background(), 8, 15)
				} else {
					err = repo.SetDeleted(context.Background(), 8, 15, operation == "delete")
				}
				switch outcome {
				case "updated":
					if err != nil {
						t.Fatal(err)
					}
				case "not found":
					if !errors.Is(err, domain.ErrNotificationNotFound) {
						t.Fatalf("err=%v", err)
					}
				default:
					if !errors.Is(err, failure) {
						t.Fatalf("err=%v", err)
					}
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
