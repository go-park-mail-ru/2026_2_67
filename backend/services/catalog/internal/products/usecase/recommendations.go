package usecase

import (
	"context"
	"time"
	"vibe_market/backend/contracts/order"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/products/domain"

	"google.golang.org/grpc"
)

type RecommendationSource interface {
	GetRecommendationSignals(context.Context, *order.RecommendationSignalsRequest) (*order.RecommendationSignalsResponse, error)
	GetProductSales(context.Context, *order.GetProductSalesRequest, ...grpc.CallOption) (*order.GetProductSalesResponse, error)
}

type RecommendationsUsecase struct {
	Repo   domain.RecommendationRepo
	Source RecommendationSource
}

type RecommendationOutDTO struct {
	domain.RecommendationProduct
	PriceResult int
}

func (u RecommendationsUsecase) Recommendations(ctx context.Context, dto domain.RecommendationsParams) ([]RecommendationOutDTO, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	signals := domain.RecommendationSignals{}
	var scores []order.ProductSales
	switch dto.Kind {
	case domain.Recommended:
		sales, err := u.Source.GetProductSales(ctx, &order.GetProductSalesRequest{})
		if err != nil {
			return nil, false, err
		}
		scores = sales.Sales
		if dto.BuyerID > 0 {
			response, err := u.Source.GetRecommendationSignals(ctx, &order.RecommendationSignalsRequest{BuyerID: dto.BuyerID})
			if err != nil {
				return nil, false, err
			}
			signals.History = response.HistoryProductIDs
		}
	case domain.Together:
		response, err := u.Source.GetRecommendationSignals(ctx, &order.RecommendationSignalsRequest{ProductID: dto.ProductID})
		if err != nil {
			return nil, false, err
		}
		scores = response.Together
	}
	for _, score := range scores {
		signals.Products = append(signals.Products, score.ProductID)
		signals.Counts = append(signals.Counts, score.Count)
	}
	databaseParams := dto
	databaseParams.Limit++
	products, err := u.Repo.Recommendations(ctx, databaseParams, signals)
	if err != nil {
		return nil, false, err
	}
	hasMore := len(products) > dto.Limit
	if hasMore {
		products = products[:dto.Limit]
	}
	result := make([]RecommendationOutDTO, 0, len(products))
	for _, p := range products {
		result = append(result, RecommendationOutDTO{RecommendationProduct: p, PriceResult: common.CalcPriceWithDiscount(p.Price, p.Discount)})
	}
	return result, hasMore, nil
}
