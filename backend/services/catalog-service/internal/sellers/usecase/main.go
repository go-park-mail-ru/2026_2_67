package usecase

import "vibe_market/backend/services/catalog-service/internal/sellers/domain"

type SellerUsecase interface {
	Sellers(dto domain.SellerSearchParams) (SellersOutDTO, error)
	Search(query string, limit uint) (SearchOutDTO, error)
}

type SellerUsecaseImpl struct {
	sellerRepo domain.SellerRepo
}

func NewSellerUsecase(sellerRepo domain.SellerRepo) *SellerUsecaseImpl {
	return &SellerUsecaseImpl{sellerRepo}
}
