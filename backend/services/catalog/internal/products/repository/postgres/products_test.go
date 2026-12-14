package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

func TestSearchByQuery(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery(`WITH matched_products`).WithArgs("phone", uint(2)).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "picture_url", "seller_name"}).AddRow(7, "Phone", "phone.jpg", "Seller"))
	got, err := NewProductRepo(db).SearchByQuery("phone", 2)
	if err != nil || len(got) != 1 || got[0].ID != 7 || got[0].PictureURL != "phone.jpg" {
		t.Fatalf("result/error = %+v/%v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSearchValidatesParametersBeforeQuery(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewProductRepo(db)
	priceMax := 5.0
	ratingMax := 6.0
	cases := []struct {
		name   string
		params domain.ProductsSearchParams
		want   error
	}{
		{name: "sort", params: domain.ProductsSearchParams{SortBy: "unknown"}, want: domain.ErrSortByInvalid},
		{name: "price", params: domain.ProductsSearchParams{SortBy: domain.SortByNew, PriceMin: 6, PriceMax: &priceMax}, want: domain.ErrPriceRangeInvalid},
		{name: "rating", params: domain.ProductsSearchParams{SortBy: domain.SortByNew, RatingMax: &ratingMax}, want: domain.ErrRatingRangeInvalid},
		{name: "cursor", params: domain.ProductsSearchParams{SortBy: domain.SortByNew, Cursor: &domain.Cursor{ID: 2}}, want: domain.ErrCursorInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, got := repo.Search(tc.params)
			if !errors.Is(got, tc.want) {
				t.Fatalf("error = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSearchReturnsProductsAndNextCursor(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	params := domain.ProductsSearchParams{SortBy: domain.SortByNew, Limit: 1, Query: "phone", Category: []string{"Electronics"}, Seller: []string{"Seller"}}
	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("phone").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`SELECT COALESCE\(MIN`).WillReturnRows(sqlmock.NewRows([]string{"min", "max"}).AddRow(1000, 2500))
	created := time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "category_id", "seller_id", "price", "discount", "name", "description", "available_count", "created_at", "updated_at", "pictures", "rating", "review_count", "seller_id", "seller_name", "avatar_url"})
	rows.AddRow(10, 2, 3, 2000, 10, "Phone", nil, 4, created, created, []byte(`["phone.jpg"]`), 4.5, 2, 3, "Seller", nil)
	rows.AddRow(9, 2, 3, 1800, 0, "Older phone", nil, 2, created.Add(-time.Hour), created, []byte(`[]`), 4, 1, 3, "Seller", nil)
	mock.ExpectQuery(`SELECT p\.id, p\.category_id`).WillReturnRows(rows)
	got, err := NewProductRepo(db).Search(params)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Products) != 1 || got.Products[0].ID != 10 || got.PriceResultMin != 1000 || got.PriceResultMax != 2500 || got.NextCursor == nil || got.NextCursor.ID != 10 || len(got.PictureURLs[0]) != 1 {
		t.Fatalf("unexpected page: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
