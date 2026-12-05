package postgres

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc"
	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

type buyerClient struct{ auth.BuyerServiceClient }

func (buyerClient) CheckBuyerExists(context.Context, *auth.CheckBuyerExistsRequest, ...grpc.CallOption) (*auth.CheckBuyerExistsResponse, error) {
	return &auth.CheckBuyerExistsResponse{Exists: true}, nil
}

type catalogClient struct {
	catalog.CatalogServiceClient
	products []catalog.Product
}

func (c catalogClient) GetProducts(context.Context, *catalog.GetProductsRequest, ...grpc.CallOption) (*catalog.GetProductsResponse, error) {
	return &catalog.GetProductsResponse{Products: c.products}, nil
}

func TestAddProductSQL(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name     string
		current  int
		queryErr error
		execErr  error
		want     error
	}{
		{name: "new product", queryErr: sql.ErrNoRows},
		{name: "existing product", current: 2},
		{name: "stock exceeded", current: 4, want: domain.ErrCountExceeded},
		{name: "query failure", queryErr: dbErr, want: dbErr},
		{name: "insert failure", execErr: dbErr, want: dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewBasketRepo(db, buyerClient{}, nil, catalogClient{products: []catalog.Product{{ID: 8, AvailableCount: 5}}})
			mock.ExpectExec("INSERT INTO basket ").WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
			q := mock.ExpectQuery("SELECT bp.count FROM basket").WithArgs(3, 8)
			if tc.queryErr != nil {
				q.WillReturnError(tc.queryErr)
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.current))
			}
			if tc.want == nil || tc.execErr != nil {
				e := mock.ExpectExec("INSERT INTO basket_product").WithArgs(3, 8, 2)
				if tc.execErr != nil {
					e.WillReturnError(tc.execErr)
				} else {
					e.WillReturnResult(sqlmock.NewResult(0, 1))
				}
			}
			if err := repo.AddProduct(3, 8, 2); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUpdateProductCountSQL(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, tc := range []struct {
		name    string
		count   int
		missing bool
		execErr error
		want    error
	}{
		{name: "update", count: 3}, {name: "delete", count: 0},
		{name: "missing", count: 1, missing: true, want: domain.ErrProductNotFoundInBasket},
		{name: "update error", count: 1, execErr: dbErr, want: dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewBasketRepo(db, buyerClient{}, nil, catalogClient{products: []catalog.Product{{ID: 8, AvailableCount: 5}}})
			q := mock.ExpectQuery("SELECT 1 FROM basket").WithArgs(3, 8)
			if tc.missing {
				q.WillReturnError(sql.ErrNoRows)
			} else {
				q.WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(1))
				var e *sqlmock.ExpectedExec
				if tc.count == 0 {
					e = mock.ExpectExec("DELETE FROM basket_product").WithArgs(3, 8)
				} else {
					e = mock.ExpectExec("UPDATE basket_product").WithArgs(3, 8, tc.count)
				}
				if tc.execErr != nil {
					e.WillReturnError(tc.execErr)
				} else {
					e.WillReturnResult(sqlmock.NewResult(0, 1))
				}
			}
			if err := repo.UpdateProductCount(3, 8, tc.count); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGetBasketSQL(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewBasketRepo(db, buyerClient{}, nil, catalogClient{products: []catalog.Product{{ID: 8, Name: "item", Price: 1000, Discount: 20}}})
	mock.ExpectExec("INSERT INTO basket ").WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT bp.product_id, bp.count").WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow(8, 2).AddRow(9, 1)).RowsWillBeClosed()
	got, err := repo.GetBasket(3)
	if err != nil {
		t.Fatal(err)
	}
	if got.BasketSum != 2000 || got.BasketSumResult != 1600 || len(got.Items) != 1 || !reflect.DeepEqual([]int64{got.Items[0].ProductID}, []int64{8}) {
		t.Fatalf("basket = %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetBasketSQLFailure(t *testing.T) {
	dbErr := errors.New("database failure")
	for _, stage := range []string{"insert", "query", "scan", "rows"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			repo := NewBasketRepo(db, buyerClient{}, nil, nil)
			e := mock.ExpectExec("INSERT INTO basket ").WithArgs(3)
			if stage == "insert" {
				e.WillReturnError(dbErr)
			} else {
				e.WillReturnResult(sqlmock.NewResult(0, 1))
				q := mock.ExpectQuery("SELECT bp.product_id, bp.count").WithArgs(3)
				switch stage {
				case "query":
					q.WillReturnError(dbErr)
				case "scan":
					q.WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow("bad", 1)).RowsWillBeClosed()
				case "rows":
					q.WillReturnRows(sqlmock.NewRows([]string{"product_id", "count"}).AddRow(8, 1).RowError(0, dbErr)).RowsWillBeClosed()
				}
			}
			_, err = repo.GetBasket(3)
			if err == nil || (stage != "scan" && !errors.Is(err, dbErr)) {
				t.Fatalf("error = %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
