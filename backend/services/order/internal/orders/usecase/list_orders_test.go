package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"vibe_market/backend/services/order/internal/orders/domain"
	"vibe_market/backend/services/order/internal/orders/usecase"
)

func TestOrdersLimitBoundaries(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name        string
		limit, want uint
		err         error
	}{
		{name: "default", limit: 0, want: 3},
		{name: "below default", limit: 2, want: 2},
		{name: "at default", limit: 3, want: 3},
		{name: "above default", limit: 4, want: 6},
		{name: "above maximum", limit: 100, want: 6, err: repoErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wantPage := domain.OrderPage{Orders: []domain.OrderView{{ID: 42}}}
			repo := orderRepoStub{orders: func(gotCtx context.Context, id int64, p domain.OrdersParams) (domain.OrderPage, error) {
				if gotCtx != ctx || id != 9 || p.Limit != tt.want || p.SortBy != domain.OrderSortByDescDate {
					t.Errorf("ctx=%v id=%d params=%#v", gotCtx, id, p)
				}
				return wantPage, tt.err
			}}
			got, err := usecase.NewOrderUsecase(repo).Orders(ctx, 9, domain.OrdersParams{Limit: tt.limit})
			if !errors.Is(err, tt.err) || !reflect.DeepEqual(got, wantPage) {
				t.Fatalf("page=%#v error=%v", got, err)
			}
		})
	}
}
