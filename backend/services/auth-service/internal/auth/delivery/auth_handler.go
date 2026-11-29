package delivery

import (
	"context"
	"vibe_market/backend/services/auth-service/internal/auth/domain"
	"vibe_market/backend/services/auth-service/internal/auth/usecase"
	buyerDomain "vibe_market/backend/services/auth-service/internal/buyers/domain"
	"vibe_market/backend/services/auth-service/internal/common"

	"go.uber.org/zap"
)

type AuthHandler struct {
	jwtMeta    domain.JwtAuthMeta
	userRepo   domain.UserRepo
	tokenRepo  domain.RefreshTokenRepo
	usecase    usecase.AuthUsecase
	buyerRepo  buyerDomain.BuyerRepo
	baseLogger *zap.Logger
}

func NewAuthHandler(jwtMeta domain.JwtAuthMeta, userRepo domain.UserRepo,
	tokenRepo domain.RefreshTokenRepo, buyerRepo buyerDomain.BuyerRepo,
	baseLogger *zap.Logger, usecase usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{jwtMeta, userRepo,
		tokenRepo, usecase, buyerRepo, baseLogger}
}

func (h *AuthHandler) logger(ctx context.Context) *zap.Logger {
	if val := ctx.Value(common.LoggerContextKey); val != nil {
		if advanced, ok := val.(*zap.Logger); ok && advanced != nil {
			return advanced
		}
	}
	return h.baseLogger
}
