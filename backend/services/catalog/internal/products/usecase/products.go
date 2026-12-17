package usecase

import (
	"errors"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/products/domain"
	sellerDomain "vibe_market/backend/services/catalog/internal/sellers/domain"
)

type ProductsOutDTO struct {
	Products       []domain.Product
	Sellers        []sellerDomain.Seller
	PricesResult   []int
	PictureURLs    [][]string
	Ratings        []float64
	ReviewCounts   []uint
	PriceResultMin int
	PriceResultMax int
	NextCursor     *domain.Cursor
}

const productsDefaultLimit = 20
const productsMaxLimit = 2 * productsDefaultLimit

func (u *ProductUsecaseImpl) Products(dto domain.ProductsSearchParams) (ProductsOutDTO, error) {
	if dto.SortBy == "" {
		dto.SortBy = domain.SortByNew
	}
	if dto.Cursor != nil && dto.Cursor.SortBy != "" && (dto.Cursor.SortBy != dto.SortBy || dto.Cursor.Query != dto.Query) {
		dto.Cursor = nil
	}
	if dto.Limit > productsMaxLimit {
		dto.Limit = productsMaxLimit
	}
	if dto.Limit == 0 {
		dto.Limit = productsDefaultLimit
	}
	dto.PriceMin *= 100
	if dto.PriceMax != nil {
		*dto.PriceMax *= 100
	}
	products, err := u.productRepo.Search(dto)
	if errors.Is(err, domain.ErrSortByInvalid) {
		return ProductsOutDTO{}, err
	}
	if errors.Is(err, domain.ErrPriceRangeInvalid) {
		return ProductsOutDTO{}, err
	}
	if errors.Is(err, domain.ErrRatingRangeInvalid) {
		return ProductsOutDTO{}, err
	}
	if errors.Is(err, domain.ErrCursorInvalid) {
		return ProductsOutDTO{}, err
	}
	if err != nil {
		return ProductsOutDTO{}, err
	}

	size := len(products.Products)
	pricesResult := make([]int, size)
	for i := range size {
		pricesResult[i] = common.CalcPriceWithDiscount(products.Products[i].Price, products.Products[i].Discount)
	}

	return ProductsOutDTO{
		Products: products.Products, Sellers: products.Sellers,
		PricesResult: pricesResult, PictureURLs: products.PictureURLs,
		Ratings: products.Ratings, ReviewCounts: products.ReviewCounts,
		PriceResultMin: products.PriceResultMin, PriceResultMax: products.PriceResultMax,
		NextCursor: products.NextCursor,
	}, nil
}
