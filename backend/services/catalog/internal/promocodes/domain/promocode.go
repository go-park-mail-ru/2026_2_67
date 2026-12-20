package domain

import (
	"context"
	"time"
)

type Promocode struct {
	Code      string
	Discount  int
	Category  string
	ExpiresAt time.Time
}
type PromocodeRepo interface {
	Public(context.Context) ([]Promocode, error)
}
