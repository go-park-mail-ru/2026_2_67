package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCreateOrderRequiresCheckoutClients(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewOrderRepo(db, nil, nil, nil)
	_, _, err = repo.CreateOrderTx(context.Background(), 1, 2, "")
	if err == nil || !strings.Contains(err.Error(), "checkout gRPC") {
		t.Fatalf("error = %v", err)
	}
}
