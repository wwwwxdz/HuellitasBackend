package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type EspecieRepository interface {
	Create(ctx context.Context, especie *entity.Especie) error
	GetAll(ctx context.Context) ([]entity.Especie, error)
	GetByID(ctx context.Context, id string) (*entity.Especie, error)
	Update(ctx context.Context, especie *entity.Especie) error
	Delete(ctx context.Context, id string) error
}
