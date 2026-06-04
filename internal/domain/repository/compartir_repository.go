package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type CompartirRepository interface {
	Compartir(ctx context.Context, idUsuario, idReporte string) error
	Descompartir(ctx context.Context, idUsuario, idReporte string) error
	EsCompartido(ctx context.Context, idUsuario, idReporte string) (bool, error)
	ObtenerTotalCompartidos(ctx context.Context, idReporte string) (int, error)
	CompartidosPorUsuario(ctx context.Context, idUsuario string) ([]entity.Compartir, error)
}
