package sellers

import (
	"net/http"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/sellers/delivery"
	"vibe_market/backend/services/catalog/internal/sellers/domain"
	"vibe_market/backend/services/catalog/internal/sellers/usecase"

	"go.uber.org/zap"
)

func NewServeMux(sellerRepo domain.SellerRepo, baseLogger *zap.Logger) *http.ServeMux {
	mux := http.NewServeMux()
	sellerUsecase := usecase.NewSellerUsecase(sellerRepo)
	sellersHandler := delivery.NewSellersHandler(sellerRepo, sellerUsecase, baseLogger)

	mux.Handle("/",
		common.RequireHTTPMethodMiddleware(http.MethodGet)(http.HandlerFunc(sellersHandler.Sellers)))
	mux.Handle("/search",
		common.RequireHTTPMethodMiddleware(http.MethodGet)(http.HandlerFunc(sellersHandler.Search)))

	return mux
}
