package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresHistorialRepository struct {
	db *gorm.DB
}

func NewPostgresHistorialRepository(db *gorm.DB) repository.HistorialReporteMascotaRepository {
	return &postgresHistorialRepository{db}
}

func (r *postgresHistorialRepository) Create(ctx context.Context, historial *entity.HistorialReporteMascota) error {
	if historial.IDHistorialReporte == "" {
		historial.IDHistorialReporte = uuid.New().String()
	}
	return r.db.WithContext(ctx).Create(historial).Error
}

func (r *postgresHistorialRepository) GetByReporteID(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error) {
	var historiales []entity.HistorialReporteMascota
	var total int64

	query := r.db.WithContext(ctx).Where("id_reporte_mascota = ?", idReporte)

	if err := query.Model(&entity.HistorialReporteMascota{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("modificado_en DESC").Limit(limit).Offset(offset).Find(&historiales).Error; err != nil {
		return nil, 0, err
	}

	return historiales, total, nil
}
