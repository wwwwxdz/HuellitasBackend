package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type HistorialReporteMascotaRepository interface {
	Create(ctx context.Context, historial *entity.HistorialReporteMascota) error
	GetByReporteID(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error)
}
