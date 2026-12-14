package usecase

import (
	"context"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type OrderUsecase interface {
	Orders(ctx context.Context, buyerID int64, params domain.OrdersParams) (domain.OrderPage, error)
	SetStatus(ctx context.Context, buyerID, orderID, statusID int64) error
}

func (u *OrderUsecaseImpl) SetStatus(ctx context.Context, buyerID, orderID, statusID int64) error {
	if buyerID <= 0 {
		return domain.ErrOrderForbidden
	}
	if orderID <= 0 {
		return domain.ErrOrderIDInvalid
	}
	if statusID <= 0 {
		return domain.ErrOrderStatusIDInvalid
	}
	return u.orderRepo.SetStatus(ctx, buyerID, orderID, statusID)
}

type OrderUsecaseImpl struct {
	orderRepo domain.OrderRepo
}

func NewOrderUsecase(orderRepo domain.OrderRepo) *OrderUsecaseImpl {
	return &OrderUsecaseImpl{orderRepo: orderRepo}
}
