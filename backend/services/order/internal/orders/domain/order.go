package domain

import (
	"context"
	"errors"
	"time"
)

type Order struct {
	ID            int64
	BuyerID       int64
	OrderStatusID int64
	PromocodeID   *int64
	PickupPointID int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ProductBasketError struct {
	ProductID  int64
	Name       string
	Seller     string
	ErrMessage string
}

var (
	ErrOrderBasketEmpty       = errors.New("корзина пуста")
	ErrOrdersNotFound         = errors.New("заказы не найдены")
	ErrOrderStockInsufficient = errors.New("товары закончились или их недостаточно")
	ErrPromocodeInvalid       = errors.New("промокод не найден или истек")
	ErrPickupPointInvalid     = errors.New("пункт выдачи не найден")
	ErrOrderMaxItemsExceeded  = errors.New("превышено максимальное количество товаров в заказе")
	ErrOrderMinAmountNotMet   = errors.New("сумма заказа меньше минимальной допустимой")
	ErrOrderNotFound          = errors.New("заказ не найден")
	ErrOrderStatusNotFound    = errors.New("статус заказа не найден")
	ErrOrderForbidden         = errors.New("нет доступа к заказу")
	ErrOrderIDInvalid         = errors.New("некорректный идентификатор заказа")
	ErrOrderStatusIDInvalid   = errors.New("некорректный идентификатор статуса заказа")
)

type OrderLimits struct {
	MaxItems  int
	MinAmount float64
}

type OrderProduct struct {
	OrderID   int64
	ProductID int64
	Count     uint
	Price     int
	CreatedAt time.Time
}

type OrderRepo interface {
	Orders(ctx context.Context, buyerID int64, params OrdersParams) (OrderPage, error)
	SetStatus(ctx context.Context, buyerID, orderID, statusID int64) error
	CreateOrderTx(ctx context.Context, buyerID, pickupPointID int64, promoCode string) (int64, []ProductBasketError, error)
	CreateOrderWithLimitsTx(ctx context.Context, buyerID, pickupPointID int64, promoCode string, limits OrderLimits) (int64, []ProductBasketError, error)
	SelectByProductIDAndBuyerID(productID int64, buyerID int64) ([]Order, error)
}
