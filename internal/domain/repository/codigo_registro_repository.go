package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type CodigoRegistroRepository interface {
	Save(ctx context.Context, codigo *entity.CodigoRegistro) error
	GetByEmail(ctx context.Context, email string) (*entity.CodigoRegistro, error)
	Delete(ctx context.Context, email string) error
}
