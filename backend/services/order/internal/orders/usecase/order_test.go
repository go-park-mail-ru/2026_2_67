package usecase_test

import (
	"context"
	"errors"
	"testing"

	"vibe_market/backend/services/order/internal/orders/domain"
	"vibe_market/backend/services/order/internal/orders/usecase"
)

type orderRepoStub struct {
	create func(context.Context, int64, int64, string, domain.OrderLimits) (int64, []domain.ProductBasketError, error)
	orders func(context.Context, int64, domain.OrdersParams) (domain.OrderPage, error)
}

func (r orderRepoStub) SetStatus(context.Context, int64, int64, int64) error {
	panic("неожиданный вызов SetStatus")
}

func (r orderRepoStub) Orders(c context.Context, id int64, p domain.OrdersParams) (domain.OrderPage, error) {
	return r.orders(c, id, p)
}
func (r orderRepoStub) CreateOrderTx(context.Context, int64, int64, string) (int64, []domain.ProductBasketError, error) {
	panic("unused")
}
func (r orderRepoStub) CreateOrderWithLimitsTx(c context.Context, a, b int64, s string, l domain.OrderLimits) (int64, []domain.ProductBasketError, error) {
	return r.create(c, a, b, s, l)
}
func (r orderRepoStub) SelectByProductIDAndBuyerID(int64, int64) ([]domain.Order, error) {
	return nil, nil
}

func TestCreateOrder(t *testing.T) {
	stock := []domain.ProductBasketError{{ProductID: 5, Name: "item"}}
	tests := []struct {
		name      string
		pickup    int64
		repoErr   error
		stock     []domain.ProductBasketError
		wantErr   error
		wantField string
	}{
		{"success", 3, nil, nil, nil, ""}, {"invalid pickup", 0, nil, nil, domain.ErrPickupPointInvalid, "pickupPointId должен быть положительным числом"}, {"missing pickup", 3, domain.ErrPickupPointInvalid, nil, domain.ErrPickupPointInvalid, "пункт выдачи не найден"}, {"invalid promo", 3, domain.ErrPromocodeInvalid, nil, domain.ErrPromocodeInvalid, "промокод не найден или истек"}, {"stock", 3, errors.New("tx failed"), stock, domain.ErrOrderStockInsufficient, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := orderRepoStub{create: func(_ context.Context, b, p int64, promo string, l domain.OrderLimits) (int64, []domain.ProductBasketError, error) {
				if promo != "CODE" && tt.name == "success" {
					t.Errorf("promo = %q", promo)
				}
				return 42, tt.stock, tt.repoErr
			}}
			got, val, stockErr, err := usecase.CreateOrderUsecase(context.Background(), usecase.CreateOrderInDTO{BuyerID: 1, PickupPointID: tt.pickup, Promocode: " CODE "}, repo)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if val.PickupPointIDErrMessage+val.PromocodeErrMessage != tt.wantField {
				t.Errorf("validation = %#v", val)
			}
			if tt.wantErr == nil && got.OrderID != 42 {
				t.Errorf("order = %#v", got)
			}
			if tt.name == "stock" && len(stockErr) != 1 {
				t.Errorf("stock errors = %#v", stockErr)
			}
		})
	}
}

func TestOrdersDefaultsAndErrors(t *testing.T) {
	repoErr := errors.New("repo failed")
	repo := orderRepoStub{orders: func(_ context.Context, id int64, p domain.OrdersParams) (domain.OrderPage, error) {
		if id != 8 || p.Limit != 6 || p.SortBy != domain.OrderSortByDescDate {
			t.Errorf("params = %#v", p)
		}
		return domain.OrderPage{}, repoErr
	}}
	_, err := usecase.NewOrderUsecase(repo).Orders(context.Background(), 8, domain.OrdersParams{Limit: 9})
	if !errors.Is(err, repoErr) {
		t.Errorf("error = %v", err)
	}
	var got domain.OrdersParams
	okRepo := orderRepoStub{orders: func(_ context.Context, _ int64, p domain.OrdersParams) (domain.OrderPage, error) {
		got = p
		return domain.OrderPage{Orders: []domain.OrderView{{ID: 1}}}, nil
	}}
	page, err := usecase.NewOrderUsecase(okRepo).Orders(context.Background(), 1, domain.OrdersParams{})
	if err != nil || len(page.Orders) != 1 || got.Limit != 3 || got.SortBy != domain.OrderSortByDescDate {
		t.Fatalf("page=%#v params=%#v err=%v", page, got, err)
	}
}
