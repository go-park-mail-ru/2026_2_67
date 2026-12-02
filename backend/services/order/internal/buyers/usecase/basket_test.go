package usecase_test

import (
	"errors"
	"testing"

	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"
)

type basketRepoStub struct {
	basket func(int64) (domain.BasketSummary, error)
	add    func(int64, int64, int) error
	update func(int64, int64, int) error
	pickup func(float64, float64) (domain.PickupPoint, error)
	promo  func(string) (*domain.Promocode, error)
}

func (r basketRepoStub) GetBasket(id int64) (domain.BasketSummary, error) { return r.basket(id) }
func (r basketRepoStub) AddProduct(a, b int64, c int) error               { return r.add(a, b, c) }
func (r basketRepoStub) UpdateProductCount(a, b int64, c int) error       { return r.update(a, b, c) }
func (r basketRepoStub) GetNearestPickupPoint(a, b float64) (domain.PickupPoint, error) {
	return r.pickup(a, b)
}
func (r basketRepoStub) GetPromocode(s string) (*domain.Promocode, error) { return r.promo(s) }

func TestBasketAndQuantities(t *testing.T) {
	repo := basketRepoStub{basket: func(int64) (domain.BasketSummary, error) {
		return domain.BasketSummary{Items: []domain.BasketItem{{ProductID: 2, CategoryName: "cat", Name: "item", Price: 1250, PriceResult: 1000, Count: 2}}, BasketSum: 2500, BasketSumResult: 2000}, nil
	}, add: func(int64, int64, int) error { return nil }, update: func(int64, int64, int) error { return nil }, pickup: func(float64, float64) (domain.PickupPoint, error) { return domain.PickupPoint{}, nil }, promo: func(string) (*domain.Promocode, error) { return nil, nil }}
	u := usecase.NewBasketUsecase(repo)
	got, err := u.Basket(1)
	if err != nil || got.BasketSum != 25 || got.BasketProducts[0].PriceResult != 10 {
		t.Fatalf("basket = %#v, error = %v", got, err)
	}
	for _, tt := range []struct {
		count  int
		update bool
	}{{0, false}, {-1, true}} {
		var err error
		if tt.update {
			err = u.UpdateProductCount(1, 2, tt.count)
		} else {
			err = u.AddProduct(1, 2, tt.count)
		}
		if !errors.Is(err, domain.ErrCountInvalid) {
			t.Errorf("count %d error = %v", tt.count, err)
		}
	}
}

func TestBasketValidationAndPreview(t *testing.T) {
	stock := domain.BasketSummary{Items: []domain.BasketItem{{ProductID: 1, Name: "out", SellerName: "seller", Price: 1000, Count: 2, AvailableCount: 1}}}
	repo := basketRepoStub{basket: func(int64) (domain.BasketSummary, error) { return stock, nil }, add: func(int64, int64, int) error { return nil }, update: func(int64, int64, int) error { return nil }, pickup: func(float64, float64) (domain.PickupPoint, error) {
		return domain.PickupPoint{Longitude: 10, Latitude: 20}, nil
	}, promo: func(string) (*domain.Promocode, error) { return nil, domain.ErrPromocodeNotFoundOrExpired }}
	u := usecase.NewBasketUsecase(repo)
	_, valErrs, _, err := u.PreviewBasket(1, usecase.PreviewBasketInDTO{Longitude: 181, Latitude: 0})
	if !errors.Is(err, domain.ErrInvalidCoordinates) || !valErrs.HasErrors() {
		t.Fatalf("validation = %#v, error = %v", valErrs, err)
	}
	_, _, stockErrs, err := u.PreviewBasket(1, usecase.PreviewBasketInDTO{Longitude: 10, Latitude: 20})
	if !errors.Is(err, domain.ErrCountExceeded) || len(stockErrs) != 1 {
		t.Fatalf("stock errors = %#v, error = %v", stockErrs, err)
	}
	empty := repo
	empty.basket = func(int64) (domain.BasketSummary, error) { return domain.BasketSummary{}, nil }
	_, _, _, err = usecase.NewBasketUsecase(empty).PreviewBasket(1, usecase.PreviewBasketInDTO{Longitude: 0, Latitude: 0})
	if !errors.Is(err, domain.ErrBasketEmpty) {
		t.Errorf("empty error = %v", err)
	}
}

func TestPreviewBasket(t *testing.T) {
	repoErr := errors.New("repository failure")
	category := int64(4)
	tests := []struct {
		name                                    string
		promo                                   *domain.Promocode
		promoErr, basketErr, pickupErr, wantErr error
		wantPrice                               float64
		wantPromoError                          bool
	}{
		{name: "without promo", wantPrice: 18},
		{name: "matching promo", promo: &domain.Promocode{Discount: 20, AvailableCategoryID: &category}, wantPrice: 14.4},
		{name: "unknown promo", promoErr: domain.ErrPromocodeNotFoundOrExpired, wantErr: domain.ErrInvalidCoordinates, wantPromoError: true},
		{name: "promo repository error", promoErr: repoErr, wantErr: repoErr},
		{name: "basket repository error", basketErr: repoErr, wantErr: repoErr},
		{name: "pickup repository error", pickupErr: repoErr, wantErr: repoErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := basketRepoStub{
				basket: func(id int64) (domain.BasketSummary, error) {
					if id != 7 {
						t.Errorf("buyer ID = %d", id)
					}
					return domain.BasketSummary{Items: []domain.BasketItem{{ProductID: 1, Name: "item", CategoryID: 4, Price: 1000, Discount: 10, Count: 2, AvailableCount: 2}}}, tt.basketErr
				},
				promo: func(code string) (*domain.Promocode, error) {
					if code != "SALE" {
						t.Errorf("promo = %q", code)
					}
					return tt.promo, tt.promoErr
				},
				pickup: func(lat, lng float64) (domain.PickupPoint, error) {
					if lat != 20 || lng != 10 {
						t.Errorf("coordinates = %v, %v", lat, lng)
					}
					return domain.PickupPoint{Latitude: 21, Longitude: 11}, tt.pickupErr
				},
			}
			dto := usecase.PreviewBasketInDTO{Latitude: 20, Longitude: 10}
			if tt.name != "without promo" && tt.name != "basket repository error" && tt.name != "pickup repository error" {
				dto.Promocode = " SALE "
			}
			got, validation, _, err := usecase.NewBasketUsecase(repo).PreviewBasket(7, dto)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if (validation.PromocodeErrMessage != "") != tt.wantPromoError {
				t.Errorf("validation = %#v", validation)
			}
			if err == nil && (got.Price != 20 || got.PriceWithDiscount != 18 || got.PriceResult != tt.wantPrice || len(got.Products) != 1 || got.PickupPoint.Latitude != 21 || got.ExpectedDeliveryDate == "") {
				t.Errorf("preview = %#v", got)
			}
		})
	}
}

func TestIsValid(t *testing.T) {
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name  string
		err   error
		items []domain.BasketItem
		want  int
	}{
		{name: "valid", items: []domain.BasketItem{{ProductID: 1, Count: 2, AvailableCount: 2}}},
		{name: "insufficient", items: []domain.BasketItem{{ProductID: 2, Count: 3, AvailableCount: 1}}, want: 1},
		{name: "repository error", err: repoErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := basketRepoStub{basket: func(int64) (domain.BasketSummary, error) { return domain.BasketSummary{Items: tt.items}, tt.err }}
			got, err := usecase.NewBasketUsecase(repo).IsValid(1)
			if !errors.Is(err, tt.err) || len(got.Products) != tt.want {
				t.Fatalf("result = %#v, error = %v", got, err)
			}
			if tt.want == 1 && (got.Products[0] != 2 || got.NewAvailableCounts[0] != 1) {
				t.Errorf("result = %#v", got)
			}
		})
	}
}
