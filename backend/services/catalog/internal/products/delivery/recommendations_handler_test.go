package delivery

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"vibe_market/backend/contracts/order"
	middleware "vibe_market/backend/services/catalog/internal/authmiddleware"
	"vibe_market/backend/services/catalog/internal/products/domain"
	"vibe_market/backend/services/catalog/internal/products/usecase"
)

type recommendationSourceStub struct{}

func (recommendationSourceStub) GetProductSales(context.Context, *order.GetProductSalesRequest, ...grpc.CallOption) (*order.GetProductSalesResponse, error) {
	return &order.GetProductSalesResponse{Sales: []order.ProductSales{{ProductID: 20, Count: 12}}}, nil
}
func (recommendationSourceStub) GetRecommendationSignals(_ context.Context, req *order.RecommendationSignalsRequest) (*order.RecommendationSignalsResponse, error) {
	if req.ProductID > 0 {
		return &order.RecommendationSignalsResponse{Together: []order.ProductSales{{ProductID: 20, Count: 4}}}, nil
	}
	return &order.RecommendationSignalsResponse{HistoryProductIDs: []int64{req.BuyerID + 1}}, nil
}

type recommendationRepoStub struct {
	params  domain.RecommendationsParams
	signals domain.RecommendationSignals
}

func (r *recommendationRepoStub) Recommendations(_ context.Context, params domain.RecommendationsParams, signals domain.RecommendationSignals) ([]domain.RecommendationProduct, error) {
	r.params, r.signals = params, signals
	if params.ProductID == 999 {
		return nil, domain.ErrProductIDNotFound
	}
	products := []domain.RecommendationProduct{
		{Product: domain.Product{ID: 20, Price: 10000, Discount: 15}, PictureURLs: []string{"/media/example.png"}},
		{Product: domain.Product{ID: 21}},
	}
	return products[params.Offset:], nil
}

func TestRecommendationsUseBuyerSignalsAndScopeTheCursor(t *testing.T) {
	repo := &recommendationRepoStub{}
	handler := RecommendationsHandler(usecase.RecommendationsUsecase{Repo: repo, Source: recommendationSourceStub{}}, domain.Recommended, zap.NewNop())
	request := func(query string, buyerID int64) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/recommendations?"+query, nil)
		req = req.WithContext(context.WithValue(req.Context(), middleware.AccessTokenPayloadKey, &middleware.AccessTokenPayload{UserID: buyerID}))
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	first := request("limit=1", 8)
	var page recommendationsResponse
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil {
		t.Fatal(err, first.Body.String())
	}
	if first.Code != 200 || len(page.Products) != 1 || page.Products[0].PriceResult != 85 || page.NextCursor == "" {
		t.Fatal(first.Code, page)
	}
	if !reflect.DeepEqual(repo.signals.History, []int64{9}) || !reflect.DeepEqual(repo.signals.Counts, []int64{12}) {
		t.Fatal(repo.signals)
	}
	query := "limit=1&cursor=" + url.QueryEscape(page.NextCursor)
	for _, test := range []struct {
		query string
		buyer int64
		want  int
	}{
		{query, 8, 200},
		{query, 9, 400},
		{"cursor=invalid", 8, 400},
		{"limit=101", 8, 400},
	} {
		if got := request(test.query, test.buyer).Code; got != test.want {
			t.Fatalf("%+v: %d", test, got)
		}
	}
}

func TestTogetherUsesOrderPairsAndChecksSourceProduct(t *testing.T) {
	repo := &recommendationRepoStub{}
	handler := RecommendationsHandler(usecase.RecommendationsUsecase{Repo: repo, Source: recommendationSourceStub{}}, domain.Together, zap.NewNop())
	for _, test := range []struct {
		id   string
		want int
	}{{"7", 200}, {"999", 404}, {"-1", 400}} {
		req := httptest.NewRequest("GET", "/products/"+test.id+"/together", nil)
		req.SetPathValue("id", test.id)
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != test.want {
			t.Fatalf("%+v: %d", test, rec.Code)
		}
		if rec.Code == 200 && (repo.params.ProductID != 7 || !reflect.DeepEqual(repo.signals.Counts, []int64{4})) {
			t.Fatal(repo.params, repo.signals)
		}
	}
}
