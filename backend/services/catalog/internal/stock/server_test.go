package stock

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	stockContract "vibe_market/backend/contracts/stock"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	insertReservationQuery    = `INSERT INTO stock_reservation\(operation_id, request_hash, status\) VALUES \(\$1, \$2, \$3\) ON CONFLICT \(operation_id\) DO NOTHING`
	reservationForUpdateQuery = `SELECT request_hash, status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`
	productForUpdateQuery     = `SELECT p\.id, p\.category_id, p\.seller_id, p\.price, p\.discount, p\.name, p\.description, p\.available_count, c\.category, s\.name, COALESCE\(\(SELECT json_agg\(pp\.picture_url ORDER BY pp\.id\) FROM product_picture pp WHERE pp\.product_id = p\.id\), '\[\]'::json\) FROM product p JOIN category c ON c\.id = p\.category_id JOIN seller s ON s\.user_id = p\.seller_id WHERE p\.id = \$1 FOR UPDATE OF p`
	loadSnapshotsQuery        = `SELECT snapshot FROM stock_reservation_item WHERE operation_id = \$1 ORDER BY product_id`
)

func newStockTest(t *testing.T) (*sql.DB, sqlmock.Sqlmock, *Server) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	return db, mock, NewServer(db)
}

func TestNormalizeItems(t *testing.T) {
	items, err := normalizeItems([]*stockContract.ReserveItem{
		{ProductID: 8, Quantity: 2}, {ProductID: 3, Quantity: 1}, {ProductID: 8, Quantity: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []normalizedItem{{ProductID: 3, Quantity: 1}, {ProductID: 8, Quantity: 6}}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("normalizeItems() = %#v, want %#v", items, want)
	}

	tests := []struct {
		name  string
		items []*stockContract.ReserveItem
		code  codes.Code
	}{
		{name: "empty", code: codes.InvalidArgument},
		{name: "nil item", items: []*stockContract.ReserveItem{nil}, code: codes.InvalidArgument},
		{name: "non-positive", items: []*stockContract.ReserveItem{{ProductID: 1, Quantity: 0}}, code: codes.InvalidArgument},
		{name: "overflow", items: []*stockContract.ReserveItem{{ProductID: 1, Quantity: math.MaxInt32}, {ProductID: 1, Quantity: 1}}, code: codes.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := normalizeItems(tt.items)
			if status.Code(err) != tt.code {
				t.Fatalf("code = %v, want %v", status.Code(err), tt.code)
			}
		})
	}
}

func TestOperationHashIsCanonical(t *testing.T) {
	first := []normalizedItem{{ProductID: 1, Quantity: 2}, {ProductID: 9, Quantity: 4}}
	if operationHash(first) != operationHash([]normalizedItem{{ProductID: 1, Quantity: 2}, {ProductID: 9, Quantity: 4}}) {
		t.Fatal("operationHash is not stable")
	}
	if operationHash(first) == operationHash([]normalizedItem{{ProductID: 1, Quantity: 3}, {ProductID: 9, Quantity: 4}}) {
		t.Fatal("operationHash ignored quantity")
	}
}

func TestReserveSuccessAndNormalizesItems(t *testing.T) {
	_, mock, server := newStockTest(t)
	operationID := "op-1"
	hash := operationHash([]normalizedItem{{ProductID: 7, Quantity: 3}, {ProductID: 12, Quantity: 1}})
	mock.ExpectBegin()
	mock.ExpectExec(insertReservationQuery).WithArgs(operationID, hash, reserved).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(reservationForUpdateQuery).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"request_hash", "status"}).AddRow(hash, reserved))
	mock.ExpectQuery(productForUpdateQuery).WithArgs(int64(7)).WillReturnRows(snapshotRows().AddRow(7, 2, 3, 1500, 10, "Phone", "", 8, "Electronics", "Seller", []byte(`["phone.jpg"]`)))
	mock.ExpectExec(`UPDATE product SET available_count = available_count - \$1, updated_at = NOW\(\) WHERE id = \$2`).WithArgs(int64(3), int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(productForUpdateQuery).WithArgs(int64(12)).WillReturnRows(snapshotRows().AddRow(12, 4, 5, 2000, 0, "Case", nil, 4, "Accessories", "Seller", []byte(`[]`)))
	mock.ExpectExec(`UPDATE product SET available_count = available_count - \$1, updated_at = NOW\(\) WHERE id = \$2`).WithArgs(int64(1), int64(12)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO stock_reservation_item\(operation_id, product_id, quantity, snapshot\) VALUES \(\$1, \$2, \$3, \$4\)`).WithArgs(operationID, int64(7), int64(3), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO stock_reservation_item\(operation_id, product_id, quantity, snapshot\) VALUES \(\$1, \$2, \$3, \$4\)`).WithArgs(operationID, int64(12), int64(1), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()

	got, err := server.Reserve(context.Background(), &stockContract.ReserveRequest{OperationID: operationID, Items: []*stockContract.ReserveItem{{ProductID: 12, Quantity: 1}, {ProductID: 7, Quantity: 1}, {ProductID: 7, Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != reserved || len(got.Items) != 2 || got.Items[0].ProductID != 7 || got.Items[0].Quantity != 3 || got.Items[1].Description != "" {
		t.Fatalf("unexpected reserve response: %+v", got)
	}
}

func TestReserveRejectsConflictingOperation(t *testing.T) {
	_, mock, server := newStockTest(t)
	operationID := "op-conflict"
	hash := operationHash([]normalizedItem{{ProductID: 7, Quantity: 1}})
	mock.ExpectBegin()
	mock.ExpectExec(insertReservationQuery).WithArgs(operationID, hash, reserved).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(reservationForUpdateQuery).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"request_hash", "status"}).AddRow("different", reserved))
	mock.ExpectRollback()

	_, err := server.Reserve(context.Background(), &stockContract.ReserveRequest{OperationID: operationID, Items: []*stockContract.ReserveItem{{ProductID: 7, Quantity: 1}}})
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("code = %v, want %v", status.Code(err), codes.AlreadyExists)
	}
}

func TestReserveRetryAndCancelledTombstone(t *testing.T) {
	for _, tt := range []struct {
		name         string
		storedHash   any
		storedStatus string
	}{
		{name: "retry", storedHash: operationHash([]normalizedItem{{ProductID: 7, Quantity: 1}}), storedStatus: committed},
		{name: "cancelled tombstone", storedHash: nil, storedStatus: cancelled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, server := newStockTest(t)
			hash := operationHash([]normalizedItem{{ProductID: 7, Quantity: 1}})
			mock.ExpectBegin()
			mock.ExpectExec(insertReservationQuery).WithArgs("op", hash, reserved).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(reservationForUpdateQuery).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"request_hash", "status"}).AddRow(tt.storedHash, tt.storedStatus))
			mock.ExpectQuery(loadSnapshotsQuery).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow([]byte(`{"product_id":7,"quantity":1}`))).RowsWillBeClosed()
			mock.ExpectCommit()
			got, err := server.Reserve(context.Background(), &stockContract.ReserveRequest{OperationID: "op", Items: []*stockContract.ReserveItem{{ProductID: 7, Quantity: 1}}})
			if err != nil || got.Status != tt.storedStatus || len(got.Items) != 1 || got.Items[0].ProductID != 7 {
				t.Fatalf("response/error = %+v/%v", got, err)
			}
		})
	}
}

func TestReserveProductFailures(t *testing.T) {
	for _, tt := range []struct {
		name string
		rows *sqlmock.Rows
		code codes.Code
	}{
		{name: "missing", rows: snapshotRows(), code: codes.NotFound},
		{name: "invalid snapshot JSON", rows: snapshotRows().AddRow(7, 2, 3, 1500, 0, "Phone", nil, 4, "Category", "Seller", []byte(`invalid`)), code: codes.Unknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, server := newStockTest(t)
			hash := operationHash([]normalizedItem{{ProductID: 7, Quantity: 1}})
			mock.ExpectBegin()
			mock.ExpectExec(insertReservationQuery).WithArgs("op", hash, reserved).WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectQuery(reservationForUpdateQuery).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"request_hash", "status"}).AddRow(hash, reserved))
			mock.ExpectQuery(productForUpdateQuery).WithArgs(int64(7)).WillReturnRows(tt.rows)
			mock.ExpectRollback()
			_, err := server.Reserve(context.Background(), &stockContract.ReserveRequest{OperationID: "op", Items: []*stockContract.ReserveItem{{ProductID: 7, Quantity: 1}}})
			if err == nil || status.Code(err) != tt.code {
				t.Fatalf("error = %v, want code %v", err, tt.code)
			}
		})
	}
}

func TestReserveInsufficientStockRollsBack(t *testing.T) {
	_, mock, server := newStockTest(t)
	operationID := "op-short"
	hash := operationHash([]normalizedItem{{ProductID: 7, Quantity: 5}})
	mock.ExpectBegin()
	mock.ExpectExec(insertReservationQuery).WithArgs(operationID, hash, reserved).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(reservationForUpdateQuery).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"request_hash", "status"}).AddRow(hash, reserved))
	mock.ExpectQuery(productForUpdateQuery).WithArgs(int64(7)).WillReturnRows(snapshotRows().AddRow(7, 2, 3, 1500, 10, "Phone", nil, 4, "Electronics", "Seller", []byte(`[]`)))
	mock.ExpectRollback()

	_, err := server.Reserve(context.Background(), &stockContract.ReserveRequest{OperationID: operationID, Items: []*stockContract.ReserveItem{{ProductID: 7, Quantity: 5}}})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("code = %v, want %v", status.Code(err), codes.FailedPrecondition)
	}
}

func TestTransitionCommitSuccess(t *testing.T) {
	_, mock, server := newStockTest(t)
	operationID := "op-commit"
	snapshot := []byte(`{"product_id":7,"price":1500,"quantity":2,"picture_urls":[]}`)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(reserved))
	mock.ExpectExec(`UPDATE stock_reservation SET status = \$1, updated_at = NOW\(\) WHERE operation_id = \$2`).WithArgs(committed, operationID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(loadSnapshotsQuery).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(snapshot)).RowsWillBeClosed()
	mock.ExpectCommit()

	got, err := server.Commit(context.Background(), &stockContract.OperationRequest{OperationID: operationID})
	if err != nil || got.Status != committed || len(got.Items) != 1 || got.Items[0].ProductID != 7 {
		t.Fatalf("response/error = %+v/%v", got, err)
	}
}

func TestTransitionCancelRefundsAndReturnsSnapshots(t *testing.T) {
	_, mock, server := newStockTest(t)
	operationID := "op-cancel"
	snapshot := []byte(`{"product_id":7,"quantity":2,"picture_urls":[]}`)
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO stock_reservation\(operation_id, request_hash, status\) VALUES \(\$1, NULL, \$2\) ON CONFLICT \(operation_id\) DO NOTHING`).WithArgs(operationID, cancelled).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(reserved))
	mock.ExpectQuery(`SELECT product_id, quantity FROM stock_reservation_item WHERE operation_id = \$1 ORDER BY product_id`).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"product_id", "quantity"}).AddRow(7, 2)).RowsWillBeClosed()
	mock.ExpectExec(`UPDATE product SET available_count = available_count \+ \$1, updated_at = NOW\(\) WHERE id = \$2`).WithArgs(int64(2), int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE stock_reservation SET status = \$1, updated_at = NOW\(\) WHERE operation_id = \$2`).WithArgs(cancelled, operationID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(loadSnapshotsQuery).WithArgs(operationID).WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(snapshot)).RowsWillBeClosed()
	mock.ExpectCommit()

	got, err := server.Cancel(context.Background(), &stockContract.OperationRequest{OperationID: operationID})
	if err != nil || got.Status != cancelled || len(got.Items) != 1 || got.Items[0].Quantity != 2 {
		t.Fatalf("response/error = %+v/%v", got, err)
	}
}

func TestTransitionAndStatusFailures(t *testing.T) {
	t.Run("commit missing operation", func(t *testing.T) {
		_, mock, server := newStockTest(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`).WithArgs("missing").WillReturnRows(sqlmock.NewRows([]string{"status"}))
		mock.ExpectRollback()
		_, err := server.Commit(context.Background(), &stockContract.OperationRequest{OperationID: "missing"})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %v, want %v", status.Code(err), codes.NotFound)
		}
	})
	t.Run("cancel cannot transition committed", func(t *testing.T) {
		_, mock, server := newStockTest(t)
		mock.ExpectBegin()
		mock.ExpectExec(`INSERT INTO stock_reservation\(operation_id, request_hash, status\) VALUES \(\$1, NULL, \$2\) ON CONFLICT \(operation_id\) DO NOTHING`).WithArgs("done", cancelled).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`).WithArgs("done").WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(committed))
		mock.ExpectRollback()
		_, err := server.Cancel(context.Background(), &stockContract.OperationRequest{OperationID: "done"})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("code = %v, want %v", status.Code(err), codes.FailedPrecondition)
		}
	})
	t.Run("status returns snapshots", func(t *testing.T) {
		_, mock, server := newStockTest(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1`).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(committed))
		mock.ExpectQuery(loadSnapshotsQuery).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow([]byte(`{"product_id":9,"quantity":1,"picture_urls":[]}`))).RowsWillBeClosed()
		mock.ExpectCommit()
		got, err := server.Status(context.Background(), &stockContract.OperationRequest{OperationID: "op"})
		if err != nil || got.Status != committed || got.Items[0].ProductID != 9 {
			t.Fatalf("response/error = %+v/%v", got, err)
		}
	})
	t.Run("status missing operation", func(t *testing.T) {
		_, mock, server := newStockTest(t)
		mock.ExpectBegin()
		mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1`).WithArgs("missing").WillReturnRows(sqlmock.NewRows([]string{"status"}))
		mock.ExpectRollback()
		_, err := server.Status(context.Background(), &stockContract.OperationRequest{OperationID: "missing"})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("code = %v, want %v", status.Code(err), codes.NotFound)
		}
	})
}

func TestCancelIdempotentAndRefundFailure(t *testing.T) {
	for _, tt := range []struct {
		name        string
		current     string
		refundCount int64
		wantCode    codes.Code
	}{
		{name: "already cancelled", current: cancelled, wantCode: codes.OK},
		{name: "refund product missing", current: reserved, refundCount: 0, wantCode: codes.FailedPrecondition},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, server := newStockTest(t)
			mock.ExpectBegin()
			mock.ExpectExec(`INSERT INTO stock_reservation\(operation_id, request_hash, status\) VALUES \(\$1, NULL, \$2\) ON CONFLICT \(operation_id\) DO NOTHING`).WithArgs("op", cancelled).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1 FOR UPDATE`).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(tt.current))
			if tt.current == reserved {
				mock.ExpectQuery(`SELECT product_id, quantity FROM stock_reservation_item WHERE operation_id = \$1 ORDER BY product_id`).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"product_id", "quantity"}).AddRow(7, 2)).RowsWillBeClosed()
				mock.ExpectExec(`UPDATE product SET available_count = available_count \+ \$1, updated_at = NOW\(\) WHERE id = \$2`).WithArgs(int64(2), int64(7)).WillReturnResult(sqlmock.NewResult(0, tt.refundCount))
				mock.ExpectRollback()
			} else {
				mock.ExpectQuery(loadSnapshotsQuery).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"snapshot"})).RowsWillBeClosed()
				mock.ExpectCommit()
			}
			got, err := server.Cancel(context.Background(), &stockContract.OperationRequest{OperationID: "op"})
			if status.Code(err) != tt.wantCode {
				t.Fatalf("error = %v, want code %v", err, tt.wantCode)
			}
			if tt.wantCode == codes.OK && (got == nil || got.Status != cancelled) {
				t.Fatalf("response = %+v", got)
			}
		})
	}
}

func TestStatusDatabaseAndSnapshotErrors(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tt := range []struct {
		name     string
		queryErr error
		snapshot []byte
	}{
		{name: "query error", queryErr: dbErr},
		{name: "invalid snapshot", snapshot: []byte(`invalid`)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, mock, server := newStockTest(t)
			mock.ExpectBegin()
			mock.ExpectQuery(`SELECT status FROM stock_reservation WHERE operation_id = \$1`).WithArgs("op").WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow(reserved))
			query := mock.ExpectQuery(loadSnapshotsQuery).WithArgs("op")
			if tt.queryErr != nil {
				query.WillReturnError(tt.queryErr)
			} else {
				query.WillReturnRows(sqlmock.NewRows([]string{"snapshot"}).AddRow(tt.snapshot)).RowsWillBeClosed()
			}
			mock.ExpectRollback()
			_, err := server.Status(context.Background(), &stockContract.OperationRequest{OperationID: "op"})
			if err == nil || (tt.queryErr != nil && !errors.Is(err, tt.queryErr)) {
				t.Fatalf("error = %v, want %v", err, tt.queryErr)
			}
		})
	}
}

func TestValidationDoesNotAccessDatabase(t *testing.T) {
	_, _, server := newStockTest(t)
	if _, err := server.Reserve(context.Background(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Reserve(nil) code = %v", status.Code(err))
	}
	if _, err := server.Commit(context.Background(), &stockContract.OperationRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Commit(empty) code = %v", status.Code(err))
	}
	if _, err := server.Status(context.Background(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Status(nil) code = %v", status.Code(err))
	}
}

func snapshotRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "category_id", "seller_id", "price", "discount", "name", "description", "available_count", "category", "seller_name", "pictures"})
}
