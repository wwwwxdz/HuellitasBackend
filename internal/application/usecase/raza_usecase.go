package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)

type RazaUseCase interface {
	Create(ctx context.Context, idEspecie, nombre string) (*entity.Raza, error)
	GetAll(ctx context.Context) ([]entity.Raza, error)
	GetByEspecie(ctx context.Context, idEspecie string) ([]entity.Raza, error)
	GetByID(ctx context.Context, id string) (*entity.Raza, error)
	Update(ctx context.Context, raza *entity.Raza) error
	Delete(ctx context.Context, id string) error
}

type razaUseCase struct {
	repo repository.RazaRepository
}

func NewRazaUseCase(repo repository.RazaRepository) RazaUseCase {
	return &razaUseCase{repo}
}

func (uc *razaUseCase) Create(ctx context.Context, idEspecie, nombre string) (*entity.Raza, error) {
	raza := &entity.Raza{
		IDRaza:    uuid.New().String(),
		IDEspecie: idEspecie,
		Nombre:    nombre,
	}
	if err := uc.repo.Create(ctx, raza); err != nil {
		return nil, err
	}
	return raza, nil
}

func (uc *razaUseCase) GetAll(ctx context.Context) ([]entity.Raza, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *razaUseCase) GetByEspecie(ctx context.Context, idEspecie string) ([]entity.Raza, error) {
	return uc.repo.GetByEspecie(ctx, idEspecie)
}

func (uc *razaUseCase) GetByID(ctx context.Context, id string) (*entity.Raza, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *razaUseCase) Update(ctx context.Context, raza *entity.Raza) error {
	return uc.repo.Update(ctx, raza)
}

func (uc *razaUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
