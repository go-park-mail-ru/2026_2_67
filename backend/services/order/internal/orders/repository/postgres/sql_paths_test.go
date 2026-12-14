package postgres

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/order/internal/orders/domain"
)

func TestOrdersEmptyAndFailures(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, stage := range []string{"empty", "begin", "query", "scan", "rows", "products", "commit"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewOrderRepo(db, nil, nil, nil)
			begin := mock.ExpectBegin()
			if stage == "begin" {
				begin.WillReturnError(dbErr)
			} else {
				q := mock.ExpectQuery(regexp.QuoteMeta(listOrdersQuery)).WithArgs(4)
				switch stage {
				case "query":
					q.WillReturnError(dbErr)
				case "scan":
					q.WillReturnRows(sqlmock.NewRows([]string{"id", "status", "created", "updated", "pickup", "promo"}).AddRow("bad", "new", time.Now(), time.Now(), 2, nil)).RowsWillBeClosed()
				case "rows":
					q.WillReturnRows(sqlmock.NewRows([]string{"id", "status", "created", "updated", "pickup", "promo"}).AddRow(1, "new", time.Now(), time.Now(), 2, nil).RowError(0, dbErr)).RowsWillBeClosed()
				case "products":
					q.WillReturnRows(sqlmock.NewRows([]string{"id", "status", "created", "updated", "pickup", "promo"}).AddRow(1, "new", time.Now(), time.Now(), 2, nil)).RowsWillBeClosed()
					mock.ExpectQuery(regexp.QuoteMeta(listProductsQuery)).WithArgs(4).WillReturnError(dbErr)
				default:
					q.WillReturnRows(sqlmock.NewRows([]string{"id", "status", "created", "updated", "pickup", "promo"})).RowsWillBeClosed()
				}
				if stage == "empty" {
					mock.ExpectCommit()
				} else if stage == "commit" {
					mock.ExpectCommit().WillReturnError(dbErr)
				} else {
					mock.ExpectRollback()
				}
			}
			page, err := repo.Orders(context.Background(), 4, domain.OrdersParams{Limit: 10})
			if stage == "empty" {
				if err != nil || len(page.Orders) != 0 {
					t.Fatalf("page = %+v, error = %v", page, err)
				}
			} else if err == nil || (stage != "scan" && !errors.Is(err, dbErr)) {
				t.Fatalf("error = %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestClaimStockOperation(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name, decision string
		order          bool
		selectErr      error
		wantErr        error
		wantDecision   string
	}{
		{name: "pending with order", decision: decisionPending, order: true, wantDecision: decisionCommit},
		{name: "pending without order", decision: decisionPending, wantDecision: decisionCancel},
		{name: "already committed", decision: decisionCommit, wantDecision: decisionCommit},
		{name: "no operation", selectErr: sql.ErrNoRows, wantErr: sql.ErrNoRows},
		{name: "query error", selectErr: dbErr, wantErr: dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewOrderRepo(db, nil, nil, nil)
			mock.ExpectBegin()
			q := mock.ExpectQuery("SELECT operation_id, decision FROM stock_operation_journal")
			if tc.selectErr != nil {
				q.WillReturnError(tc.selectErr)
				mock.ExpectRollback()
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"operation_id", "decision"}).AddRow("op", tc.decision))
				if tc.decision == decisionPending {
					order := mock.ExpectQuery(`SELECT id FROM "order"`).WithArgs("op")
					if tc.order {
						order.WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
						mock.ExpectExec("UPDATE stock_operation_journal SET order_id").WithArgs("op", 42).WillReturnResult(sqlmock.NewResult(0, 1))
					} else {
						order.WillReturnError(sql.ErrNoRows)
					}
				}
				mock.ExpectQuery("UPDATE stock_operation_journal SET decision").WithArgs("op", tc.wantDecision).WillReturnRows(sqlmock.NewRows([]string{"attempts"}).AddRow(3))
				mock.ExpectCommit()
			}
			got, err := repo.claimStockOperation(context.Background())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (got.OperationID != "op" || got.Decision != tc.wantDecision || got.Attempt != 3) {
				t.Fatalf("operation = %+v", got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSelectProductSales(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, stage := range []string{"success", "query", "scan", "rows"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewOrderRepo(db, nil, nil, nil)
			q := mock.ExpectQuery("SELECT op.product_id, SUM")
			switch stage {
			case "query":
				q.WillReturnError(dbErr)
			case "scan":
				q.WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow("bad", 2)).RowsWillBeClosed()
			case "rows":
				q.WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow(8, 2).RowError(0, dbErr)).RowsWillBeClosed()
			default:
				q.WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow(8, 2).AddRow(9, 5)).RowsWillBeClosed()
			}
			got, err := repo.SelectProductSales(context.Background())
			if stage == "success" {
				if err != nil || len(got) != 2 || got[0].ProductID != 8 || got[1].Count != 5 {
					t.Fatalf("sales = %+v, error = %v", got, err)
				}
			} else if err == nil || (stage != "scan" && !errors.Is(err, dbErr)) {
				t.Fatalf("error = %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestInsertStockJournal(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, stage := range []string{"success", "begin", "insert", "commit"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewOrderRepo(db, nil, nil, nil)
			begin := mock.ExpectBegin()
			if stage == "begin" {
				begin.WillReturnError(dbErr)
			} else {
				exec := mock.ExpectExec("INSERT INTO stock_operation_journal").WithArgs("op", []byte("[]"), decisionPending)
				if stage == "insert" {
					exec.WillReturnError(dbErr)
					mock.ExpectRollback()
				} else {
					exec.WillReturnResult(sqlmock.NewResult(0, 1))
					commit := mock.ExpectCommit()
					if stage == "commit" {
						commit.WillReturnError(dbErr)
					}
				}
			}
			err = repo.insertStockJournal(context.Background(), "op", []byte("[]"))
			if stage == "success" && err != nil || stage != "success" && !errors.Is(err, dbErr) {
				t.Fatalf("error = %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSelectByProductIDAndBuyerID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectQuery(`SELECT o.id, o.buyer_id`).WithArgs(8, 3).WillReturnRows(
		sqlmock.NewRows([]string{"id", "buyer_id", "status", "promo", "pickup", "created", "updated"}).
			AddRow(42, 3, 4, nil, 7, now, now).AddRow(43, 3, 1, 9, 7, now, now),
	).RowsWillBeClosed()
	orders, err := NewOrderRepo(db, nil, nil, nil).SelectByProductIDAndBuyerID(8, 3)
	if err != nil || len(orders) != 2 || orders[0].PromocodeID != nil || orders[1].PromocodeID == nil || *orders[1].PromocodeID != 9 || orders[0].CreatedAt != now {
		t.Fatalf("orders = %+v, error = %v", orders, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
