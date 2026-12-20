package products

import (
	"net/http"
	authmiddleware "vibe_market/backend/services/catalog/internal/authmiddleware"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/ordersclient"
	"vibe_market/backend/services/catalog/internal/products/delivery"
	"vibe_market/backend/services/catalog/internal/products/domain"
	"vibe_market/backend/services/catalog/internal/products/usecase"

	"go.uber.org/zap"
)

func NewServeMux(productRepo interface {
	domain.ProductRepo
	domain.RecommendationRepo
}, productReviewRepo domain.ProductReviewRepo, orderRepo interface {
	ordersclient.Repo
	usecase.RecommendationSource
}, onlineConf delivery.FlagEvaluator, logger *zap.Logger, authClient *authmiddleware.Client) *http.ServeMux {
	mux := http.NewServeMux()

	productUsecase := usecase.NewProductUsecase(productRepo)
	productUsecase.SetOrderRepo(orderRepo)
	productReviewUsecase := usecase.NewProductReviewUsecase(productReviewRepo, orderRepo)

	productsHandler := delivery.NewProductsHandler(productRepo, productUsecase, productReviewUsecase, logger)
	productsHandler.SetOnlineConf(onlineConf)
	mux.Handle("/search", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(productsHandler.Search)))
	mux.Handle("/", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(productsHandler.Products)))

	mux.Handle("/{id}", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		authClient.OptionalMiddleware(http.HandlerFunc(productsHandler.Product)),
	))
	mux.Handle("/{id}/reviews", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productsHandler.GetProductReviews(w, r)
		case http.MethodPost:
			authClient.Middleware(http.HandlerFunc(productsHandler.PostProductReview)).ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	mux.Handle("/{product_id}/reviews/{buyer_id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			productsHandler.GetProductReview(w, r)
		case http.MethodPatch:
			authClient.Middleware(http.HandlerFunc(productsHandler.PatchProductReview)).ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))

	recommendations := usecase.RecommendationsUsecase{Repo: productRepo, Source: orderRepo}
	featured := delivery.RecommendationsHandler(recommendations, domain.Recommended, logger)
	authenticatedFeatured := authClient.Middleware(featured)
	mux.Handle("GET /recommendations", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, supplied := r.Header["Authorization"]; supplied {
			authenticatedFeatured.ServeHTTP(w, r)
			return
		}
		featured.ServeHTTP(w, r)
	}))
	mux.Handle("GET /{id}/similar", delivery.RecommendationsHandler(recommendations, domain.Similar, logger))
	mux.Handle("GET /{id}/together", delivery.RecommendationsHandler(recommendations, domain.Together, logger))

	return mux
}
