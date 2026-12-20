package grpcserver

import (
	"context"
	"vibe_market/backend/contracts/order"
)

type RecommendationRepository interface {
	RecommendationHistory(context.Context, int64) ([]int64, error)
	BoughtTogether(context.Context, int64) ([]order.ProductSales, error)
}

type RecommendationServer struct{ repository RecommendationRepository }

func NewRecommendationServer(repository RecommendationRepository) *RecommendationServer {
	return &RecommendationServer{repository: repository}
}

func (s *RecommendationServer) GetSignals(ctx context.Context, req *order.RecommendationSignalsRequest) (*order.RecommendationSignalsResponse, error) {
	var response order.RecommendationSignalsResponse
	var err error
	if req.BuyerID > 0 {
		response.HistoryProductIDs, err = s.repository.RecommendationHistory(ctx, req.BuyerID)
	}
	if err == nil && req.ProductID > 0 {
		response.Together, err = s.repository.BoughtTogether(ctx, req.ProductID)
	}
	return &response, err
}
