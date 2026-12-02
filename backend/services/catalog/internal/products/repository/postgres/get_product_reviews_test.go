package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

func TestProductReviewSelectRequiresBuyerClient(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = NewProductReviewRepo(db).SelectByProductID(context.Background(), structToReviewParams())
	if err == nil || !strings.Contains(err.Error(), "клиент Auth") {
		t.Fatalf("error = %v", err)
	}
}

func structToReviewParams() domain.ProductReviewsParams { return domain.ProductReviewsParams{} }
