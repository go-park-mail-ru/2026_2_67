package postgres

import (
	"context"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	"vibe_market/backend/contracts/stock"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type checkoutTransport struct {
	t          *testing.T
	operation  string
	reserveErr error
	status     string
}

func (c *checkoutTransport) Invoke(_ context.Context, method string, args, reply any, _ ...grpc.CallOption) error {
	switch {
	case strings.HasSuffix(method, "/GetPickupPointsByIDs"):
		if !reflect.DeepEqual(args.(*auth.GetPickupPointsByIDsRequest).PickupPointIDs, []int64{7}) {
			c.t.Fatal(args)
		}
		*reply.(*auth.GetPickupPointsByIDsResponse) = auth.GetPickupPointsByIDsResponse{PickupPoints: []auth.PickupPoint{{PickupPointID: 7}}}
	case strings.HasSuffix(method, "/GetProducts"):
		if !reflect.DeepEqual(args.(*catalog.GetProductsRequest).ProductIDs, []int64{8}) {
			c.t.Fatal(args)
		}
		*reply.(*catalog.GetProductsResponse) = catalog.GetProductsResponse{Products: []catalog.Product{{ID: 8, AvailableCount: 5, Name: "item", SellerName: "seller"}}}
	case strings.HasSuffix(method, "/GetPromocode"):
		if args.(*catalog.GetPromocodeRequest).Code != "SAVE" {
			c.t.Fatal(args)
		}
		category := int64(4)
		*reply.(*catalog.GetPromocodeResponse) = catalog.GetPromocodeResponse{Promocode: &catalog.Promocode{ID: 9, Discount: 10, AvailableCategoryID: &category}}
	case strings.HasSuffix(method, "/Reserve"):
		req := args.(*stock.ReserveRequest)
		if req.OperationID != c.operation || !reflect.DeepEqual(req.Items, []*stock.ReserveItem{{ProductID: 8, Quantity: 2}}) {
			c.t.Fatalf("reserve request: %+v", req)
		}
		if c.reserveErr != nil {
			return c.reserveErr
		}
		*reply.(*stock.ReserveResponse) = stock.ReserveResponse{Status: "reserved", Items: []*stock.ProductSnapshot{{ProductID: 8, Quantity: 2, Price: 1000, Discount: 20, CategoryID: 4}}}
	case strings.HasSuffix(method, "/Commit"), strings.HasSuffix(method, "/Cancel"):
		if args.(*stock.OperationRequest).OperationID != "op" {
			c.t.Fatal(args)
		}
		if c.reserveErr != nil {
			return c.reserveErr
		}
		*reply.(*stock.OperationResponse) = stock.OperationResponse{Status: c.status}
	default:
		c.t.Fatalf("unexpected method %s", method)
	}
	return nil
}

func (c *checkoutTransport) NewStream(context.Context, *grpc.StreamDesc, string, ...grpc.CallOption) (grpc.ClientStream, error) {
	panic("unexpected stream")
}

type operationArgument struct{ transport *checkoutTransport }

func (a operationArgument) Match(v driver.Value) bool {
	s, ok := v.(string)
	if !ok || len(s) != 36 {
		return false
	}
	if a.transport.operation == "" {
		a.transport.operation = s
	}
	return a.transport.operation == s
}

func TestCheckoutTransaction(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, stage := range []string{"success", "empty", "max", "minimum", "reserve", "stock shortage", "insert item", "journal decision", "commit"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			transport := &checkoutTransport{t: t}
			repo := NewOrderRepo(db, auth.NewPickupPointServiceClient(transport), catalog.NewCatalogServiceClient(transport), stock.NewStockServiceClient(transport))
			mock.ExpectBegin()
			rows := sqlmock.NewRows([]string{"product_id", "count"})
			if stage != "empty" {
				rows.AddRow(8, 2)
			}
			mock.ExpectQuery("SELECT bp.product_id, bp.count").WithArgs(3).WillReturnRows(rows).RowsWillBeClosed()
			limits := domain.OrderLimits{}
			if stage == "max" {
				limits.MaxItems = 1
			}
			if stage == "minimum" {
				limits.MinAmount = 15
			}
			if stage != "empty" && stage != "max" {
				op := operationArgument{transport}
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO stock_operation_journal").WithArgs(op, []byte(`[{"product_id":8,"quantity":2}]`), decisionPending).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
				mock.ExpectQuery("SELECT decision FROM stock_operation_journal").WithArgs(op).WillReturnRows(sqlmock.NewRows([]string{"decision"}).AddRow(decisionPending))
				if stage == "reserve" {
					transport.reserveErr = dbErr
				}
				if stage == "stock shortage" {
					transport.reserveErr = status.Error(codes.FailedPrecondition, "insufficient")
				}
				if stage != "minimum" && stage != "reserve" && stage != "stock shortage" {
					mock.ExpectQuery(`INSERT INTO "order"`).WithArgs(3, 9, 7, op).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
					item := mock.ExpectExec("INSERT INTO order_product").WithArgs(42, 8, 2, 720)
					if stage == "insert item" {
						item.WillReturnError(dbErr)
					} else {
						item.WillReturnResult(sqlmock.NewResult(0, 1))
						mock.ExpectExec("DELETE FROM basket_product").WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
						update := mock.ExpectExec("UPDATE stock_operation_journal SET decision").WithArgs(decisionCommit, 42, op, decisionPending)
						if stage == "journal decision" {
							update.WillReturnResult(sqlmock.NewResult(0, 0))
						} else {
							update.WillReturnResult(sqlmock.NewResult(0, 1))
							commit := mock.ExpectCommit()
							if stage == "commit" {
								commit.WillReturnError(dbErr)
							}
						}
					}
				}
			}
			if stage != "success" && stage != "commit" {
				mock.ExpectRollback()
			}
			id, stockErrors, err := repo.CreateOrderWithLimitsTx(context.Background(), 3, 7, " SAVE ", limits)
			switch stage {
			case "success":
				if err != nil || id != 42 || len(stockErrors) != 0 {
					t.Fatalf("%d %v %v", id, stockErrors, err)
				}
			case "empty":
				if !errors.Is(err, domain.ErrOrderBasketEmpty) {
					t.Fatal(err)
				}
			case "max":
				if !errors.Is(err, domain.ErrOrderMaxItemsExceeded) {
					t.Fatal(err)
				}
			case "minimum":
				if !errors.Is(err, domain.ErrOrderMinAmountNotMet) {
					t.Fatal(err)
				}
			case "stock shortage":
				if !errors.Is(err, domain.ErrOrderStockInsufficient) || len(stockErrors) != 1 || stockErrors[0].ProductID != 8 || stockErrors[0].Name != "item" || stockErrors[0].Seller != "seller" {
					t.Fatalf("stock errors = %+v, error = %v", stockErrors, err)
				}
			case "reserve", "insert item", "commit":
				if !errors.Is(err, dbErr) {
					t.Fatal(err)
				}
			default:
				if err == nil {
					t.Fatal("expected error")
				}
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReconcileOnce(t *testing.T) {
	rpcErr := errors.New("stock unavailable")
	for _, tc := range []struct {
		name, decision, response string
		rpcErr                   error
		failed                   bool
	}{
		{"commit", decisionCommit, "committed", nil, false},
		{"cancel", decisionCancel, "cancelled", nil, false},
		{"rpc error", decisionCommit, "", rpcErr, true},
		{"unexpected status", decisionCancel, "reserved", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			transport := &checkoutTransport{t: t, status: tc.response, reserveErr: tc.rpcErr}
			repo := NewOrderRepo(db, nil, nil, stock.NewStockServiceClient(transport))
			mock.ExpectBegin()
			mock.ExpectQuery("SELECT operation_id, decision FROM stock_operation_journal").WillReturnRows(sqlmock.NewRows([]string{"operation_id", "decision"}).AddRow("op", tc.decision))
			mock.ExpectQuery("UPDATE stock_operation_journal SET decision").WithArgs("op", tc.decision).WillReturnRows(sqlmock.NewRows([]string{"attempts"}).AddRow(3))
			mock.ExpectCommit()
			if tc.failed {
				mock.ExpectExec("UPDATE stock_operation_journal SET lease_until = NULL").WithArgs("op", tc.decision, 3).WillReturnResult(sqlmock.NewResult(0, 1))
			} else {
				mock.ExpectExec("UPDATE stock_operation_journal SET stock_status").WithArgs(tc.response, "op", tc.decision, 3).WillReturnResult(sqlmock.NewResult(0, 1))
			}
			err = repo.reconcileOnce(context.Background())
			if tc.failed != (err != nil) || tc.rpcErr != nil && !errors.Is(err, tc.rpcErr) {
				t.Fatalf("error: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
