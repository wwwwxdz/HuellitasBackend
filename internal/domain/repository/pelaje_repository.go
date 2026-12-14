package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type PelajeRepository interface {
	Create(ctx context.Context, pelaje *entity.Pelaje) error
	FindAll(ctx context.Context) ([]entity.Pelaje, error)
	FindByID(ctx context.Context, id string) (*entity.Pelaje, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Pelaje, error)
	Update(ctx context.Context, pelaje *entity.Pelaje) error
	Delete(ctx context.Context, id string) error
}
