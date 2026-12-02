package usecase

import (
	"errors"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/ordersclient"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

type ProductOutDTO struct {
	domain.ProductByID
	PriceResult int
}

func (u *ProductUsecaseImpl) Product(id int64, buyerID *int64) (ProductOutDTO, error) {
	var (
		result            = ProductOutDTO{}
		err         error = nil
		repoBuyerID int64 = 0
	)
	if buyerID != nil {
		repoBuyerID = *buyerID
	}
	result.ProductByID, err = u.productRepo.SelectByID(id, repoBuyerID)
	if err != nil {
		return result, err
	}
	if buyerID != nil && !result.WasReview {
		if u.orderRepo == nil {
			return ProductOutDTO{}, errors.New("клиент Order для проверки покупки не настроен")
		}
		orders, err := u.orderRepo.SelectByProductIDAndBuyerID(id, *buyerID)
		if err != nil && !errors.Is(err, ordersclient.ErrOrdersNotFound) {
			return ProductOutDTO{}, err
		}
		for _, order := range orders {
			if order.OrderStatusID == domain.OrderStatusIDCanPostReview {
				result.CanReview = true
				break
			}
		}
	}
	result.PriceResult = common.CalcPriceWithDiscount(result.Price, result.Discount)
	return result, nil
}
