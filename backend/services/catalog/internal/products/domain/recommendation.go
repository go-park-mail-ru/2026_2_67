package domain

import "context"

type RecommendationKind string

const (
	Recommended RecommendationKind = "recommendations"
	Similar     RecommendationKind = "similar"
	Together    RecommendationKind = "together"
)

type RecommendationsParams struct {
	Kind      RecommendationKind
	ProductID int64
	BuyerID   int64
	Offset    int
	Limit     int
}

type RecommendationProduct struct {
	Product
	SellerName      string
	SellerAvatarURL string
	PictureURLs     []string
	Rating          float64
	ReviewsCount    uint
}

type RecommendationSignals struct {
	History  []int64
	Products []int64
	Counts   []int64
}

type RecommendationRepo interface {
	Recommendations(context.Context, RecommendationsParams, RecommendationSignals) ([]RecommendationProduct, error)
}
