package categories

import (
	"net/http"
	"vibe_market/backend/services/catalog/internal/categories/delivery"
	"vibe_market/backend/services/catalog/internal/categories/domain"
	"vibe_market/backend/services/catalog/internal/common"

	"go.uber.org/zap"
)

func NewServeMux(categoryRepo domain.CategoryRepo, baseLogger *zap.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	categoriesHandler := delivery.NewCategoriesHandler(categoryRepo, baseLogger)

	mux.Handle("/search", common.RequireHTTPMethodMiddleware(http.MethodGet)(
		http.HandlerFunc(categoriesHandler.Search)))
	handler := common.RequireHTTPMethodMiddleware(http.MethodGet)(http.HandlerFunc(categoriesHandler.Categories))
	mux.Handle("/", handler)

	return mux
}
