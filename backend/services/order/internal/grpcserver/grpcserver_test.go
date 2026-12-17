package grpcserver

import (
	"context"
	"errors"
	"testing"

	orderContract "vibe_market/backend/contracts/order"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type orderRepoFake struct {
	orders []domain.Order
	sales  []orderContract.ProductSales
	err    error
	pid    int64
	bid    int64
}

func (r *orderRepoFake) SelectByProductIDAndBuyerID(productID, buyerID int64) ([]domain.Order, error) {
	r.pid, r.bid = productID, buyerID
	return r.orders, r.err
}
func (r *orderRepoFake) SelectProductSales(context.Context) ([]orderContract.ProductSales, error) {
	return r.sales, r.err
}

func TestServerCanBuyerReviewProduct(t *testing.T) {
	repo := &orderRepoFake{orders: []domain.Order{{OrderStatusID: 2}, {OrderStatusID: 4}}}
	got, err := NewServer(repo).CanBuyerReviewProduct(context.Background(), &orderContract.CanBuyerReviewProductRequest{ProductID: 11, BuyerID: 22})
	if err != nil || !got.Allowed || repo.pid != 11 || repo.bid != 22 {
		t.Fatalf("allowed result = %#v, %v", got, err)
	}
	repo.orders = []domain.Order{{OrderStatusID: 2}}
	got, err = NewServer(repo).CanBuyerReviewProduct(context.Background(), &orderContract.CanBuyerReviewProductRequest{ProductID: 11, BuyerID: 22})
	if err != nil || got.Allowed {
		t.Fatalf("denied result = %#v, %v", got, err)
	}
	repo.err = errors.New("repository failure")
	if got, err = NewServer(repo).CanBuyerReviewProduct(context.Background(), &orderContract.CanBuyerReviewProductRequest{}); got != nil || err == nil {
		t.Fatalf("error result = %#v, %v", got, err)
	}
}

func TestServerGetProductSales(t *testing.T) {
	want := []orderContract.ProductSales{{ProductID: 3, Count: 8}}
	got, err := NewServer(&orderRepoFake{sales: want}).GetProductSales(context.Background(), &orderContract.GetProductSalesRequest{})
	if err != nil || len(got.Sales) != 1 || got.Sales[0] != want[0] {
		t.Fatalf("GetProductSales() = %#v, %v", got, err)
	}
	if got, err := NewServer(&orderRepoFake{err: errors.New("repository failure")}).GetProductSales(context.Background(), &orderContract.GetProductSalesRequest{}); got != nil || err == nil {
		t.Fatalf("error result = %#v, %v", got, err)
	}
}
