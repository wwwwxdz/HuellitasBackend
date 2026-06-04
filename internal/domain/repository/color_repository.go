package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ColorRepository interface {
	Create(ctx context.Context, color *entity.Color) error
	FindAll(ctx context.Context) ([]entity.Color, error)
	FindByID(ctx context.Context, id string) (*entity.Color, error)
	Update(ctx context.Context, color *entity.Color) error
	Delete(ctx context.Context, id string) error
}
