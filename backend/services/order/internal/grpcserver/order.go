package grpcserver

import (
	"context"

	orderContract "vibe_market/backend/contracts/order"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type OrderRepository interface {
	SelectByProductIDAndBuyerID(productID, buyerID int64) ([]domain.Order, error)
	SelectProductSales(ctx context.Context) ([]orderContract.ProductSales, error)
}

type Server struct{ repository OrderRepository }

func NewServer(repository OrderRepository) *Server { return &Server{repository: repository} }

func (s *Server) CanBuyerReviewProduct(ctx context.Context, request *orderContract.CanBuyerReviewProductRequest) (*orderContract.CanBuyerReviewProductResponse, error) {
	orders, err := s.repository.SelectByProductIDAndBuyerID(request.ProductID, request.BuyerID)
	if err != nil {
		return nil, err
	}
	for _, item := range orders {
		if item.OrderStatusID == 4 {
			return &orderContract.CanBuyerReviewProductResponse{Allowed: true}, nil
		}
	}
	return &orderContract.CanBuyerReviewProductResponse{}, nil
}

func (s *Server) GetProductSales(ctx context.Context, request *orderContract.GetProductSalesRequest) (*orderContract.GetProductSalesResponse, error) {
	sales, err := s.repository.SelectProductSales(ctx)
	if err != nil {
		return nil, err
	}
	return &orderContract.GetProductSalesResponse{Sales: sales}, nil
}
