package usecase

import (
	"context"
	"vibe_market/backend/services/catalog/internal/promocodes/domain"
)

type PromocodeUsecase struct{ repo domain.PromocodeRepo }

func NewPromocodeUsecase(repo domain.PromocodeRepo) *PromocodeUsecase {
	return &PromocodeUsecase{repo: repo}
}
func (u *PromocodeUsecase) Public(ctx context.Context) ([]domain.Promocode, error) {
	return u.repo.Public(ctx)
}
