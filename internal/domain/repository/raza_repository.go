package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type RazaRepository interface {
	Create(ctx context.Context, raza *entity.Raza) error
	GetAll(ctx context.Context) ([]entity.Raza, error)
	GetByEspecie(ctx context.Context, idEspecie string) ([]entity.Raza, error)
	GetByID(ctx context.Context, id string) (*entity.Raza, error)
	Update(ctx context.Context, raza *entity.Raza) error
	Delete(ctx context.Context, id string) error
}
