package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type SolicitudDesbaNeoRepository interface {
	Create(ctx context.Context, s *entity.SolicitudDesbaneo) error
	GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error)
	GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error)
	GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error)
	Resolver(ctx context.Context, id, idModerador, estado string, respuesta string) error
}
