package delivery

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.uber.org/zap"
	middleware "vibe_market/backend/services/catalog/internal/authmiddleware"
	"vibe_market/backend/services/catalog/internal/products/domain"
	"vibe_market/backend/services/catalog/internal/products/usecase"
)

//easyjson:json
type recommendationsResponse struct {
	Products   []productResponse `json:"products"`
	NextCursor string            `json:"nextCursor"`
}

func RecommendationsHandler(u usecase.RecommendationsUsecase, kind domain.RecommendationKind, logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := domain.RecommendationsParams{Kind: kind, Limit: 20}
		var err error
		if kind != domain.Recommended {
			params.ProductID, err = strconv.ParseInt(r.PathValue("id"), 10, 64)
			if err != nil || params.ProductID < 1 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		if token, ok := r.Context().Value(middleware.AccessTokenPayloadKey).(*middleware.AccessTokenPayload); ok {
			params.BuyerID = token.UserID
		}
		query := r.URL.Query()
		if query.Has("limit") {
			params.Limit, err = strconv.Atoi(query.Get("limit"))
			if err != nil || params.Limit < 1 || params.Limit > 100 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		prefix := fmt.Sprintf("%s:%d:%d:", kind, params.BuyerID, params.ProductID)
		if query.Has("cursor") {
			raw, decodeErr := base64.RawURLEncoding.DecodeString(query.Get("cursor"))
			value, matched := strings.CutPrefix(string(raw), prefix)
			params.Offset, err = strconv.Atoi(value)
			if decodeErr != nil || !matched || err != nil || params.Offset < 1 || params.Offset > 2147483547 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}
		products, more, err := u.Recommendations(r.Context(), params)
		if errors.Is(err, domain.ErrProductIDNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			logger.Error("Не удалось получить рекомендации", zap.Error(err))
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		response := recommendationsResponse{Products: make([]productResponse, 0, len(products))}
		for _, p := range products {
			response.Products = append(response.Products, productResponse{
				ID: p.ID, Name: p.Name, PictureURLs: p.PictureURLs, Price: float64(p.Price) / 100,
				Discount: p.Discount, PriceResult: float64(p.PriceResult) / 100, AvailableCount: p.AvailableCount,
				Rating: p.Rating, ReviewsCount: p.ReviewsCount, SellerID: p.SellerID, SellerName: p.SellerName, SellerAvatarURL: p.SellerAvatarURL,
			})
		}
		if more {
			response.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(prefix + strconv.Itoa(params.Offset+params.Limit)))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, no-store")
		_ = json.NewEncoder(w).Encode(response)
	}
}
