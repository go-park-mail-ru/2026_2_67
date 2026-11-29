package domain

import "context"

type Buyer struct {
	UserID int64
	Name   string
}

type BuyerRepo interface {
	InsertTx(ctx context.Context, buyer Buyer) error
}
