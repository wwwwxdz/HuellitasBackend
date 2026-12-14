package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

type TamanioUseCase interface {
	Create(ctx context.Context, tamanio *entity.Tamanio) error
	GetAll(ctx context.Context) ([]entity.Tamanio, error)
	GetByID(ctx context.Context, id string) (*entity.Tamanio, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Tamanio, error)
	Update(ctx context.Context, tamanio *entity.Tamanio) error
	Delete(ctx context.Context, id string) error
}

type tamanioUseCase struct {
	repo repository.TamanioRepository
}

func NewTamanioUseCase(repo repository.TamanioRepository) TamanioUseCase {
	return &tamanioUseCase{repo: repo}
}

func (uc *tamanioUseCase) Create(ctx context.Context, tamanio *entity.Tamanio) error {
	return uc.repo.Create(ctx, tamanio)
}

func (uc *tamanioUseCase) GetAll(ctx context.Context) ([]entity.Tamanio, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *tamanioUseCase) GetByID(ctx context.Context, id string) (*entity.Tamanio, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *tamanioUseCase) GetBySlug(ctx context.Context, slug string) (*entity.Tamanio, error) {
	return uc.repo.FindBySlug(ctx, slug)
}

func (uc *tamanioUseCase) Update(ctx context.Context, tamanio *entity.Tamanio) error {
	return uc.repo.Update(ctx, tamanio)
}

func (uc *tamanioUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
