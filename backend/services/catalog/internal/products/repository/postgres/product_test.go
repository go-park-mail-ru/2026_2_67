package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

func TestSelectByID(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	description := "Useful product"
	avatar := "https://avatar"
	columns := []string{"id", "category_id", "seller_id", "price", "discount", "name", "description", "available_count", "created_at", "updated_at", "seller_name", "avatar_url", "category", "pictures", "rating", "reviews_count", "marks_count", "rating_1_count", "rating_2_count", "rating_3_count", "rating_4_count", "rating_5_count"}

	t.Run("success and review flag", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mock.ExpectQuery(`SELECT p\.id, p\.category_id`).WithArgs(int64(12)).WillReturnRows(sqlmock.NewRows(columns).AddRow(12, 3, 4, 1999, 10, "Phone", &description, 7, created, created, "Seller", &avatar, "Electronics", []byte(`["one.jpg","two.jpg"]`), 4.5, 2, 3, 0, 0, 1, 1, 1))
		mock.ExpectQuery(`SELECT EXISTS`).WithArgs(int64(12), int64(55)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

		got, err := NewProductRepo(db).SelectByID(12, 55)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != 12 || got.Price != 1999 || got.Discount != 10 || got.Description == nil || *got.Description != description || len(got.PictureURLS) != 2 || !got.WasReview || got.Rating != 4.5 {
			t.Fatalf("unexpected product: %+v", got)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mock.ExpectQuery(`SELECT p\.id, p\.category_id`).WithArgs(int64(12)).WillReturnRows(sqlmock.NewRows(columns))
		_, err = NewProductRepo(db).SelectByID(12, 55)
		if !errors.Is(err, domain.ErrProductIDNotFound) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("invalid pictures JSON", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mock.ExpectQuery(`SELECT p\.id, p\.category_id`).WithArgs(int64(12)).WillReturnRows(sqlmock.NewRows(columns).AddRow(12, 3, 4, 1999, 10, "Phone", nil, 7, created, created, "Seller", nil, "Electronics", []byte(`not-json`), 0, 0, 0, 0, 0, 0, 0, 0))
		_, err = NewProductRepo(db).SelectByID(12, 55)
		if err == nil {
			t.Fatal("expected JSON error")
		}
	})
}
