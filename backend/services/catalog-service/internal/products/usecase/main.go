package usecase

import (
	"vibe_market/backend/services/catalog-service/internal/ordersclient"
	"vibe_market/backend/services/catalog-service/internal/products/domain"
)

type ProductUsecase interface {
	Product(id int64, buyerID *int64) (ProductOutDTO, error)
	Products(dto domain.ProductsSearchParams) (ProductsOutDTO, error)
	Search(query string, limit uint) (SearchOutDTO, error)
}

type ProductReviewUsecase interface {
	PostProductReview(dto PostProductReviewInDTO) (PostProductReviewOutDTO, error)
	GetProductReviews(dto GetProductReviewsInDTO) (GetProductReviewsOutDTO, error)
	GetProductReview(dto GetProductReviewInDTO) (GetProductReviewOutDTO, error)
	PatchProductReview(dto PatchProductReviewInDTO) (PatchProductReviewOutDTO, error)
}

type ProductUsecaseImpl struct {
	productRepo domain.ProductRepo
}

type ProductReviewUsecaseImpl struct {
	productReviewRepo domain.ProductReviewRepo
	orderRepo         ordersclient.Repo
}

func NewProductUsecase(productRepo domain.ProductRepo) *ProductUsecaseImpl {
	return &ProductUsecaseImpl{productRepo: productRepo}
}

func NewProductReviewUsecase(productReviewRepo domain.ProductReviewRepo, orderRepo ordersclient.Repo) *ProductReviewUsecaseImpl {
	return &ProductReviewUsecaseImpl{productReviewRepo: productReviewRepo, orderRepo: orderRepo}
}
