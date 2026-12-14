package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type TamanioRepository interface {
	Create(ctx context.Context, tamanio *entity.Tamanio) error
	FindAll(ctx context.Context) ([]entity.Tamanio, error)
	FindByID(ctx context.Context, id string) (*entity.Tamanio, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Tamanio, error)
	Update(ctx context.Context, tamanio *entity.Tamanio) error
	Delete(ctx context.Context, id string) error
}
