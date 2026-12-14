package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

type PelajeUseCase interface {
	Create(ctx context.Context, pelaje *entity.Pelaje) error
	GetAll(ctx context.Context) ([]entity.Pelaje, error)
	GetByID(ctx context.Context, id string) (*entity.Pelaje, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Pelaje, error)
	Update(ctx context.Context, pelaje *entity.Pelaje) error
	Delete(ctx context.Context, id string) error
}

type pelajeUseCase struct {
	repo repository.PelajeRepository
}

func NewPelajeUseCase(repo repository.PelajeRepository) PelajeUseCase {
	return &pelajeUseCase{repo: repo}
}

func (uc *pelajeUseCase) Create(ctx context.Context, pelaje *entity.Pelaje) error {
	return uc.repo.Create(ctx, pelaje)
}

func (uc *pelajeUseCase) GetAll(ctx context.Context) ([]entity.Pelaje, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *pelajeUseCase) GetByID(ctx context.Context, id string) (*entity.Pelaje, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *pelajeUseCase) GetBySlug(ctx context.Context, slug string) (*entity.Pelaje, error) {
	return uc.repo.FindBySlug(ctx, slug)
}

func (uc *pelajeUseCase) Update(ctx context.Context, pelaje *entity.Pelaje) error {
	return uc.repo.Update(ctx, pelaje)
}

func (uc *pelajeUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
