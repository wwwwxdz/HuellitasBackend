package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// AvistamientoRepository define los métodos de acceso a datos para la entidad Avistamiento.
type AvistamientoRepository interface {
	Create(ctx context.Context, avistamiento *entity.Avistamiento) error
	GetByID(ctx context.Context, id string) (*entity.Avistamiento, error)
	GetByReporteID(ctx context.Context, reporteID string) ([]entity.Avistamiento, error)
	UpdateEstado(ctx context.Context, id string, estado int) error
	CreateImagen(ctx context.Context, imagen *entity.ImagenAvistamiento) error
	Delete(ctx context.Context, id string) error
}
