package postgres

import (
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"vibe_market/backend/services/catalog/internal/sellers/domain"
)

func TestNewSellerRepo(t *testing.T) {
	if NewSellerRepo(nil) == nil {
		t.Fatal("NewSellerRepo returned nil")
	}
}

func sellerRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"user_id", "name", "description", "avatar_url"})
}

func newSellerRepoTest(t *testing.T) (*SellerRepoPostgres, sqlmock.Sqlmock) {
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
	return NewSellerRepo(db), mock
}

func TestSellerSearchByQuery(t *testing.T) {
	repo, mock := newSellerRepoTest(t)
	mock.ExpectQuery("WITH q").WithArgs("books", uint(2)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "name", "avatar_url"}).AddRow(4, "Seller", "avatar")).RowsWillBeClosed()

	got, err := repo.SearchByQuery("books", 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Seller{{UserID: 4, Name: "Seller", AvatarURL: strPtr("avatar")}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SearchByQuery() = %#v, want %#v", got, want)
	}
}

func TestSellerSearchByQueryErrors(t *testing.T) {
	repo, mock := newSellerRepoTest(t)
	mock.ExpectQuery("WITH q").WithArgs("x").WillReturnError(errors.New("query failed"))
	if _, err := repo.SearchByQuery("x", 0); err == nil || !strings.Contains(err.Error(), "ошибка поиска продавцов") {
		t.Fatalf("error = %v", err)
	}
}

func TestSellerSearchBuildsFiltersAndMapsRows(t *testing.T) {
	repo, mock := newSellerRepoTest(t)
	priceMax, ratingMax := 100.0, 5.0
	params := domain.SellerSearchParams{Category: []string{"Books", ""}, Query: "pen", PriceMin: 10, PriceMax: &priceMax, RatingMin: 2, RatingMax: &ratingMax, Offset: 3, Limit: 7}
	mock.ExpectQuery("SELECT s.user_id").WithArgs(driver.Value("Books"), driver.Value("pen"), driver.Value("%pen%"), 10.0, 100.0, 2.0, 5.0, 0, uint(3), uint(7)).WillReturnRows(sellerRows().AddRow(1, "A", nil, nil)).RowsWillBeClosed()

	got, err := repo.Search(params)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].UserID != 1 || got[0].Name != "A" || got[0].Description != nil {
		t.Fatalf("Search() = %#v", got)
	}
}

func strPtr(value string) *string { return &value }
