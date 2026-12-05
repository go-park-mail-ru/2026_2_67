package delivery

import (
	"context"
	"vibe_market/backend/services/auth/internal/buyers/domain"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
	"vibe_market/backend/services/auth/internal/common"

	"go.uber.org/zap"
)

type BuyersHandler struct {
	avatarRepo domain.BuyerAvatarRepo
	usecase    *usecase.BuyerUsecase
	baseLogger *zap.Logger
}

func NewBuyersHandler(logger *zap.Logger, avatarRepo domain.BuyerAvatarRepo, buyerUsecase *usecase.BuyerUsecase) *BuyersHandler {
	return &BuyersHandler{avatarRepo: avatarRepo, usecase: buyerUsecase, baseLogger: logger}
}

func (h *BuyersHandler) logger(ctx context.Context) *zap.Logger {
	if logger, ok := ctx.Value(common.LoggerContextKey).(*zap.Logger); ok && logger != nil {
		return logger
	}
	return h.baseLogger
}
