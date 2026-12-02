package postgres

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

func TestBasketValidation(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewBasketRepo(db, nil, nil, nil)
	if !errors.Is(repo.AddProduct(1, 2, 0), domain.ErrCountInvalid) {
		t.Fatal("invalid count was accepted")
	}
}
