package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"google.golang.org/grpc"
	"vibe_market/backend/contracts/order"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

type recommendationsSourceStub struct {
	salesErr, signalsErr error
	signalRequests       []order.RecommendationSignalsRequest
	salesCalls           int
}

func (s *recommendationsSourceStub) GetProductSales(context.Context, *order.GetProductSalesRequest, ...grpc.CallOption) (*order.GetProductSalesResponse, error) {
	s.salesCalls++
	return &order.GetProductSalesResponse{Sales: []order.ProductSales{{ProductID: 20, Count: 7}}}, s.salesErr
}
func (s *recommendationsSourceStub) GetRecommendationSignals(_ context.Context, req *order.RecommendationSignalsRequest) (*order.RecommendationSignalsResponse, error) {
	s.signalRequests = append(s.signalRequests, *req)
	return &order.RecommendationSignalsResponse{HistoryProductIDs: []int64{12}, Together: []order.ProductSales{{ProductID: 21, Count: 3}}}, s.signalsErr
}

type recommendationsRepoStub struct {
	params   domain.RecommendationsParams
	signals  domain.RecommendationSignals
	products []domain.RecommendationProduct
	err      error
	calls    int
}

func (r *recommendationsRepoStub) Recommendations(_ context.Context, params domain.RecommendationsParams, signals domain.RecommendationSignals) ([]domain.RecommendationProduct, error) {
	r.params, r.signals = params, signals
	r.calls++
	return r.products, r.err
}

func TestRecommendationsSelectSignalsAndPreservePrice(t *testing.T) {
	for _, tt := range []struct {
		name           string
		kind           domain.RecommendationKind
		buyer, product int64
		want           domain.RecommendationSignals
		sales          int
		requests       []order.RecommendationSignalsRequest
	}{
		{"anonymous", domain.Recommended, 0, 0, domain.RecommendationSignals{Products: []int64{20}, Counts: []int64{7}}, 1, nil},
		{"personal", domain.Recommended, 8, 0, domain.RecommendationSignals{History: []int64{12}, Products: []int64{20}, Counts: []int64{7}}, 1, []order.RecommendationSignalsRequest{{BuyerID: 8}}},
		{"together", domain.Together, 0, 9, domain.RecommendationSignals{Products: []int64{21}, Counts: []int64{3}}, 0, []order.RecommendationSignalsRequest{{ProductID: 9}}},
		{"similar", domain.Similar, 0, 9, domain.RecommendationSignals{}, 0, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := &recommendationsSourceStub{}
			repo := &recommendationsRepoStub{products: []domain.RecommendationProduct{{Product: domain.Product{ID: 20, Price: 10000, Discount: 15}}, {Product: domain.Product{ID: 21}}}}
			dto := domain.RecommendationsParams{Kind: tt.kind, BuyerID: tt.buyer, ProductID: tt.product, Limit: 1, Offset: 5}
			items, more, err := (RecommendationsUsecase{Repo: repo, Source: source}).Recommendations(context.Background(), dto)
			if err != nil || !more || len(items) != 1 || items[0].ID != 20 || items[0].PriceResult != 8500 {
				t.Fatalf("items=%+v more=%v err=%v", items, more, err)
			}
			if repo.params.Limit != 2 || repo.params.Offset != 5 || dto.Limit != 1 || !reflect.DeepEqual(repo.signals, tt.want) || source.salesCalls != tt.sales || !reflect.DeepEqual(source.signalRequests, tt.requests) {
				t.Fatalf("params=%+v signals=%+v source=%+v", repo.params, repo.signals, source)
			}
		})
	}
}

func TestRecommendationsPropagateFailuresWithoutPartialResults(t *testing.T) {
	failure := errors.New("источник недоступен")
	for _, name := range []string{"sales", "personal", "together", "repository"} {
		t.Run(name, func(t *testing.T) {
			source := &recommendationsSourceStub{}
			repo := &recommendationsRepoStub{}
			dto := domain.RecommendationsParams{Kind: domain.Recommended, Limit: 20}
			switch name {
			case "sales":
				source.salesErr = failure
			case "personal":
				dto.BuyerID = 8
				source.signalsErr = failure
			case "together":
				dto.Kind = domain.Together
				dto.ProductID = 9
				source.signalsErr = failure
			case "repository":
				dto.Kind = domain.Similar
				repo.err = failure
			}
			items, more, err := (RecommendationsUsecase{Repo: repo, Source: source}).Recommendations(context.Background(), dto)
			if !errors.Is(err, failure) || items != nil || more {
				t.Fatalf("items=%+v more=%v err=%v", items, more, err)
			}
			if name != "repository" && repo.calls != 0 {
				t.Fatal("repository called after source failure")
			}
		})
	}
}
