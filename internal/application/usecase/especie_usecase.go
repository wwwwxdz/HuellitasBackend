package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)

type EspecieUseCase interface {
	Create(ctx context.Context, nombre, iconoURL string) (*entity.Especie, error)
	GetAll(ctx context.Context) ([]entity.Especie, error)
	GetByID(ctx context.Context, id string) (*entity.Especie, error)
	Update(ctx context.Context, especie *entity.Especie) error
	Delete(ctx context.Context, id string) error
}

type especieUseCase struct {
	repo repository.EspecieRepository
}

func NewEspecieUseCase(repo repository.EspecieRepository) EspecieUseCase {
	return &especieUseCase{repo}
}

func (uc *especieUseCase) Create(ctx context.Context, nombre, iconoURL string) (*entity.Especie, error) {
	especie := &entity.Especie{
		IDEspecie: uuid.New().String(),
		Nombre:    nombre,
		IconoURL:  iconoURL,
	}
	if err := uc.repo.Create(ctx, especie); err != nil {
		return nil, err
	}
	return especie, nil
}

func (uc *especieUseCase) GetAll(ctx context.Context) ([]entity.Especie, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *especieUseCase) GetByID(ctx context.Context, id string) (*entity.Especie, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *especieUseCase) Update(ctx context.Context, especie *entity.Especie) error {
	return uc.repo.Update(ctx, especie)
}

func (uc *especieUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
