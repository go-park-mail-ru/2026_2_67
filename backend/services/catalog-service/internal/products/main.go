package products

import (
	"net/http"
	"vibe_market/backend/services/catalog-service/internal/authmiddleware"
	"vibe_market/backend/services/catalog-service/internal/common"
	"vibe_market/backend/services/catalog-service/internal/ordersclient"
	"vibe_market/backend/services/catalog-service/internal/products/delivery"
	"vibe_market/backend/services/catalog-service/internal/products/domain"
	"vibe_market/backend/services/catalog-service/internal/products/usecase"

	"go.uber.org/zap"
)

func NewServeMux(productRepo domain.ProductRepo, productReviewRepo domain.ProductReviewRepo, orderRepo ordersclient.Repo, onlineConf delivery.FlagEvaluator, logger *zap.Logger, jwtSecret []byte) *http.ServeMux {
	mux := http.NewServeMux()

	productUsecase := usecase.NewProductUsecase(productRepo)
	productReviewUsecase := usecase.NewProductReviewUsecase(productReviewRepo, orderRepo)

	productsHandler := delivery.NewProductsHandler(productRepo, productUsecase, productReviewUsecase, logger, jwtSecret)
	productsHandler.SetOnlineConf(onlineConf)
	mux.Handle("/search", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(productsHandler.Search)))
	mux.Handle("/", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(productsHandler.Products)))

	mux.Handle("/{id}", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(productsHandler.Product),
	))
	mux.Handle("/{id}/reviews", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productsHandler.GetProductReviews(w, r)
		case http.MethodPost:
			middleware.DefaultAuthMiddleware(jwtSecret)(http.HandlerFunc(productsHandler.PostProductReview)).ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	mux.Handle("/{product_id}/reviews/{buyer_id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productsHandler.GetProductReview(w, r)
		case http.MethodPatch:
			middleware.DefaultAuthMiddleware(jwtSecret)(http.HandlerFunc(productsHandler.PatchProductReview)).ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))

	return mux
}
