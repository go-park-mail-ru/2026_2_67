package usecase_test

import (
	"errors"
	"testing"

	"vibe_market/backend/services/catalog/internal/categories/domain"
	"vibe_market/backend/services/catalog/internal/categories/usecase"
)

type categoryRepoStub struct {
	search func(domain.CategoriesSearchParams) ([]domain.Category, error)
	query  func(string, uint) ([]domain.Category, error)
}

func (r categoryRepoStub) Search(p domain.CategoriesSearchParams) ([]domain.Category, error) {
	return r.search(p)
}
func (r categoryRepoStub) SearchByQuery(q string, l uint) ([]domain.Category, error) {
	return r.query(q, l)
}

func TestCategories(t *testing.T) {
	price := 25.5
	var got domain.CategoriesSearchParams
	repo := categoryRepoStub{search: func(p domain.CategoriesSearchParams) ([]domain.Category, error) {
		got = p
		return []domain.Category{{ID: 1}}, nil
	}, query: func(string, uint) ([]domain.Category, error) { return nil, nil }}
	out, err := usecase.NewCategoryUsecase(repo).Categories(domain.CategoriesSearchParams{PriceMin: 10, PriceMax: &price})
	if err != nil || len(out.Categories) != 1 || got.SortBy != domain.SortByNew || got.PriceMin != 1000 || *got.PriceMax != 2550 {
		t.Fatalf("out=%#v params=%#v err=%v", out, got, err)
	}
	if _, err = usecase.NewCategoryUsecase(categoryRepoStub{search: func(domain.CategoriesSearchParams) ([]domain.Category, error) { return nil, domain.ErrSortByInvalid }}).Categories(domain.CategoriesSearchParams{}); !errors.Is(err, domain.ErrSortByInvalid) {
		t.Errorf("error=%v", err)
	}
}

func TestSearch(t *testing.T) {
	repo := categoryRepoStub{query: func(q string, l uint) ([]domain.Category, error) {
		if q != "phone" || l != 4 {
			t.Errorf("query=%q limit=%d", q, l)
		}
		return []domain.Category{{ID: 2}}, nil
	}}
	out, err := usecase.NewCategoryUsecase(repo).Search("phone", 4)
	if err != nil || len(out.Categories) != 1 {
		t.Fatalf("out=%#v err=%v", out, err)
	}
}
