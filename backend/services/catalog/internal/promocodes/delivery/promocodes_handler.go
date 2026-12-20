package delivery

import (
	"encoding/json"
	"net/http"
	"time"
	"vibe_market/backend/services/catalog/internal/promocodes/usecase"
)

type publicResponse struct {
	Code      string    `json:"code"`
	Discount  int       `json:"discount"`
	Category  string    `json:"category"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func Public(u *usecase.PromocodeUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := u.Public(r.Context())
		if err != nil {
			http.Error(w, "?? ??????? ???????? ?????????", http.StatusInternalServerError)
			return
		}
		response := make([]publicResponse, 0, len(items))
		for _, item := range items {
			response = append(response, publicResponse{item.Code, item.Discount, item.Category, item.ExpiresAt})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}
}
