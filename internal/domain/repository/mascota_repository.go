package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ReporteMascotaRepository interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	FindAll(ctx context.Context) ([]entity.ReporteMascota, error)
	FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota) error
	Delete(ctx context.Context, id string) error
}
