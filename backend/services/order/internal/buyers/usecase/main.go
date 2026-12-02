package usecase

import (
	"vibe_market/backend/services/order/internal/buyers/domain"
)

type BasketUsecase interface {
	Basket(buyerID int64) (BasketOutDTO, error)
	IsValid(buyerID int64) (IsValidOutDTO, error)
	AddProduct(buyerID int64, productID int64, count int) error
	UpdateProductCount(buyerID int64, productID int64, count int) error
	PreviewBasket(buyerID int64, dto PreviewBasketInDTO) (PreviewBasketOutDTO, PreviewBasketValidationErrors, []domain.ProductStockError, error)
}

type BasketUsecaseImpl struct {
	basketRepo domain.BasketRepo
}

func NewBasketUsecase(basketRepo domain.BasketRepo) *BasketUsecaseImpl {
	return &BasketUsecaseImpl{basketRepo: basketRepo}
}
