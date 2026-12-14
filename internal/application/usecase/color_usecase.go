package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

type ColorUseCase interface {
	Create(ctx context.Context, color *entity.Color) error
	GetAll(ctx context.Context) ([]entity.Color, error)
	GetByID(ctx context.Context, id string) (*entity.Color, error)
	Update(ctx context.Context, color *entity.Color) error
	Delete(ctx context.Context, id string) error
}

type colorUseCase struct {
	repo repository.ColorRepository
}

func NewColorUseCase(repo repository.ColorRepository) ColorUseCase {
	return &colorUseCase{repo: repo}
}

func (uc *colorUseCase) Create(ctx context.Context, color *entity.Color) error {
	return uc.repo.Create(ctx, color)
}

func (uc *colorUseCase) GetAll(ctx context.Context) ([]entity.Color, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *colorUseCase) GetByID(ctx context.Context, id string) (*entity.Color, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *colorUseCase) Update(ctx context.Context, color *entity.Color) error {
	return uc.repo.Update(ctx, color)
}

func (uc *colorUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
