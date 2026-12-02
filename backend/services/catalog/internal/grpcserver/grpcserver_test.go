package grpcserver

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strconv"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"vibe_market/backend/contracts/catalog"
)

func newCatalogServerTest(t *testing.T) (*Server, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.ValueConverterOption(arrayValueConverter{}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	return NewServer(db), mock
}

type arrayValueConverter struct{}

func (arrayValueConverter) ConvertValue(value any) (driver.Value, error) {
	if values, ok := value.([]int64); ok {
		return "{" + formatInt64Array(values) + "}", nil
	}
	return driver.DefaultParameterConverter.ConvertValue(value)
}

func formatInt64Array(values []int64) string {
	result := ""
	for i, value := range values {
		if i > 0 {
			result += ","
		}
		result += strconv.FormatInt(value, 10)
	}
	return result
}

func TestGetProductsPreservesRequestedOrderAndMapsFields(t *testing.T) {
	server, mock := newCatalogServerTest(t)
	mock.ExpectQuery(`(?s)^\s*SELECT p\.id, p\.name.*`).WithArgs(sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{
		"id", "name", "description", "category_id", "category", "seller_id", "seller", "avatar", "available", "price", "discount", "pictures",
	}).AddRow(3, "Three", "desc", 2, "Phones", 7, "Seller", nil, 4, 100, 10, []byte(`[]`)).AddRow(9, "Nine", "desc", 2, "Phones", 7, "Seller", "avatar.jpg", 2, 200, 0, []byte(`["nine.jpg"]`)))
	got, err := server.GetProducts(context.Background(), &catalog.GetProductsRequest{ProductIDs: []int64{9, 3}})
	if err != nil || len(got.Products) != 2 || got.Products[0].ID != 9 || got.Products[0].SellerAvatarURL == nil || *got.Products[0].SellerAvatarURL != "avatar.jpg" || got.Products[0].PictureURLs[0] != "nine.jpg" || got.Products[1].ID != 3 || got.Products[1].SellerAvatarURL != nil {
		t.Fatalf("GetProducts() = %#v, %v", got, err)
	}
}

func TestGetProductsHandlesEmptyAndMalformedPictures(t *testing.T) {
	server, _ := newCatalogServerTest(t)
	got, err := server.GetProducts(context.Background(), &catalog.GetProductsRequest{})
	if err != nil || got.Products == nil || len(got.Products) != 0 {
		t.Fatalf("empty GetProducts() = %#v, %v", got, err)
	}
	server, mock := newCatalogServerTest(t)
	mock.ExpectQuery(`(?s)^\s*SELECT p\.id, p\.name.*`).WithArgs(sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{
		"id", "name", "description", "category_id", "category", "seller_id", "seller", "avatar", "available", "price", "discount", "pictures",
	}).AddRow(9, "Nine", "desc", 2, "Phones", 7, "Seller", nil, 2, 200, 0, []byte(`[{bad json]`)))
	got, err = server.GetProducts(context.Background(), &catalog.GetProductsRequest{ProductIDs: []int64{9}})
	if got != nil || status.Code(err) != codes.Internal {
		t.Fatalf("malformed pictures = %#v, %v", got, err)
	}
}

func TestGetPromocodeValidationNotFoundAndSuccess(t *testing.T) {
	server, _ := newCatalogServerTest(t)
	got, err := server.GetPromocode(context.Background(), &catalog.GetPromocodeRequest{Code: "  "})
	if got != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatalf("blank code = %#v, %v", got, err)
	}
	server, mock := newCatalogServerTest(t)
	mock.ExpectQuery(`(?s)^SELECT id, code, available_category_id.*`).WithArgs("MISSING").WillReturnError(sql.ErrNoRows)
	got, err = server.GetPromocode(context.Background(), &catalog.GetPromocodeRequest{Code: " MISSING "})
	if got != nil || status.Code(err) != codes.NotFound {
		t.Fatalf("missing code = %#v, %v", got, err)
	}
	server, mock = newCatalogServerTest(t)
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectQuery(`(?s)^SELECT id, code, available_category_id.*`).WithArgs("save10").WillReturnRows(sqlmock.NewRows([]string{"id", "code", "category", "discount", "start", "end"}).AddRow(8, "SAVE10", int64(4), int32(10), start, start.Add(time.Hour)))
	got, err = server.GetPromocode(context.Background(), &catalog.GetPromocodeRequest{Code: " save10 "})
	if err != nil || got.Promocode == nil || got.Promocode.ID != 8 || got.Promocode.AvailableCategoryID == nil || *got.Promocode.AvailableCategoryID != 4 || got.Promocode.StartDatetime != start.Format(time.RFC3339Nano) {
		t.Fatalf("successful promocode = %#v, %v", got, err)
	}
}

func TestGetPromocodesPreservesRequestedOrder(t *testing.T) {
	server, mock := newCatalogServerTest(t)
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mock.ExpectQuery(`(?s)^SELECT id, code, available_category_id.*`).WithArgs(sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{"id", "code", "category", "discount", "start", "end"}).AddRow(3, "THREE", nil, 5, start, start.Add(time.Hour)).AddRow(9, "NINE", nil, 10, start, start.Add(time.Hour)))
	got, err := server.GetPromocodes(context.Background(), &catalog.GetPromocodesRequest{PromocodeIDs: []int64{9, 3}})
	if err != nil || len(got.Promocodes) != 2 || got.Promocodes[0].ID != 9 || got.Promocodes[1].ID != 3 {
		t.Fatalf("GetPromocodes() = %#v, %v", got, err)
	}
}
