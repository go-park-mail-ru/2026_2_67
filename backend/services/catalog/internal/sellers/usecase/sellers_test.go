package usecase_test

import (
	"errors"
	"reflect"
	"testing"

	"vibe_market/backend/services/catalog/internal/sellers/domain"
	"vibe_market/backend/services/catalog/internal/sellers/usecase"
)

type sellerRepo struct {
	search func(domain.SellerSearchParams) ([]domain.Seller, error)
	query  func(string, uint) ([]domain.Seller, error)
}

func (r sellerRepo) Search(p domain.SellerSearchParams) ([]domain.Seller, error) { return r.search(p) }
func (r sellerRepo) SearchByQuery(q string, limit uint) ([]domain.Seller, error) {
	return r.query(q, limit)
}

func TestSellers(t *testing.T) {
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name             string
		limit, wantLimit uint
		withMax          bool
		err              error
	}{
		{"defaults", 0, 10, true, nil},
		{"explicit limit and no maximum", 4, 4, false, nil},
		{"repository error", 1, 1, false, repoErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			max := 12.5
			params := domain.SellerSearchParams{Limit: tt.limit, PriceMin: 2.5, Query: "shop", Offset: 3, Category: []string{"books"}}
			if tt.withMax {
				params.PriceMax = &max
			}
			want := []domain.Seller{{UserID: 8, Name: "shop"}}
			u := usecase.NewSellerUsecase(sellerRepo{search: func(p domain.SellerSearchParams) ([]domain.Seller, error) {
				if p.Limit != tt.wantLimit || p.PriceMin != 250 || p.Query != "shop" || p.Offset != 3 || !reflect.DeepEqual(p.Category, []string{"books"}) || (tt.withMax && (p.PriceMax == nil || *p.PriceMax != 1250)) || (!tt.withMax && p.PriceMax != nil) {
					t.Errorf("unexpected parameters: %#v", p)
				}
				return want, tt.err
			}})
			got, err := u.Sellers(params)
			if !errors.Is(err, tt.err) || !reflect.DeepEqual(got.Sellers, want) {
				t.Fatalf("got %#v, error %v", got, err)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	repoErr := errors.New("repository failure")
	for _, errResult := range []error{nil, repoErr} {
		u := usecase.NewSellerUsecase(sellerRepo{query: func(q string, limit uint) ([]domain.Seller, error) {
			if q != "query" || limit != 7 {
				t.Errorf("query=%q limit=%d", q, limit)
			}
			return []domain.Seller{{UserID: 2}}, errResult
		}})
		got, err := u.Search("query", 7)
		if !errors.Is(err, errResult) {
			t.Fatalf("error=%v", err)
		}
		if errResult == nil && !reflect.DeepEqual(got.Sellers, []domain.Seller{{UserID: 2}}) {
			t.Fatalf("result=%#v", got)
		}
		if errResult != nil && got.Sellers != nil {
			t.Fatalf("result on error=%#v", got)
		}
	}
}
