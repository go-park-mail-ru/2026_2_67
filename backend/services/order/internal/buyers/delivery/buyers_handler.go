package delivery

import (
	"context"
	"vibe_market/backend/services/order/internal/buyers/usecase"
	"vibe_market/backend/services/order/internal/common"

	"go.uber.org/zap"
)

type BuyersHandler struct {
	basketUsecase usecase.BasketUsecase
	baseLogger    *zap.Logger
}

func NewBuyersHandler(
	baseLogger *zap.Logger,
	basketUsecase usecase.BasketUsecase,
) *BuyersHandler {
	return &BuyersHandler{
		baseLogger:    baseLogger,
		basketUsecase: basketUsecase,
	}
}

func (h *BuyersHandler) logger(ctx context.Context) *zap.Logger {
	if val := ctx.Value(common.LoggerContextKey); val != nil {
		if l, ok := val.(*zap.Logger); ok && l != nil {
			return l
		}
	}
	return h.baseLogger
}
