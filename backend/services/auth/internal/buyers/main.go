package buyers

import (
	"net/http"
	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/middleware"
	"vibe_market/backend/services/auth/internal/buyers/delivery"
	"vibe_market/backend/services/auth/internal/buyers/domain"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
	"vibe_market/backend/services/auth/internal/common"

	"go.uber.org/zap"
)

func NewServeMux(buyerRepo domain.BuyerRepo, userRepo authDomain.UserRepo, avatarRepo domain.BuyerAvatarRepo, logger *zap.Logger, secret []byte) *http.ServeMux {
	mux := http.NewServeMux()
	h := delivery.NewBuyersHandler(logger, avatarRepo, usecase.NewBuyerUsecase(buyerRepo, avatarRepo, userRepo))
	mux.Handle("/{id}/profile", common.MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet:   middleware.DefaultAuthMiddleware(secret)(http.HandlerFunc(h.Buyer)),
		http.MethodPatch: middleware.DefaultAuthMiddleware(secret)(http.HandlerFunc(h.PatchBuyer)),
	}))
	return mux
}
