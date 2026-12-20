package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPublicFiltersAndHandlesDatabaseFailures(t *testing.T) {
	failure := errors.New("ошибка БД")
	columns := []string{"code", "discount", "category", "end_datetime"}
	for _, name := range []string{"active", "empty", "query error", "scan error", "row error"} {
		t.Run(name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectQuery(`WHERE p.is_public AND now\(\) BETWEEN p.start_datetime AND p.end_datetime ORDER BY p.end_datetime, p.id LIMIT 100`)
			expires := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
			rows := sqlmock.NewRows(columns)
			switch name {
			case "query error":
				query.WillReturnError(failure)
			case "scan error":
				query.WillReturnRows(rows.AddRow("VIBE10", "invalid", "", expires))
			case "row error":
				query.WillReturnRows(rows.AddRow("VIBE10", 10, "", expires).RowError(0, failure))
			case "active":
				query.WillReturnRows(rows.AddRow("VIBE10", 10, "", expires)).RowsWillBeClosed()
			default:
				query.WillReturnRows(rows).RowsWillBeClosed()
			}
			items, err := NewPromocodeRepo(db).Public(context.Background())
			if name == "active" {
				if err != nil || len(items) != 1 || items[0].Code != "VIBE10" || items[0].Discount != 10 || !items[0].ExpiresAt.Equal(expires) {
					t.Fatalf("items=%+v err=%v", items, err)
				}
			} else if name == "empty" {
				if err != nil || items == nil || len(items) != 0 {
					t.Fatalf("items=%+v err=%v", items, err)
				}
			} else if err == nil {
				t.Fatal("expected database error")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
