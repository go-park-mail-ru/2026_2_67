package ordersclient

import "errors"

var ErrOrdersNotFound = errors.New("заказы не найдены")

type Order struct {
	OrderStatusID int64
}

type Repo interface {
	SelectByProductIDAndBuyerID(productID int64, buyerID int64) ([]Order, error)
}
