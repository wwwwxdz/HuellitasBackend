package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresReporteMascotaRepository struct {
	db *gorm.DB
}

func NewPostgresReporteMascotaRepository(db *gorm.DB) repository.ReporteMascotaRepository {
	return &postgresReporteMascotaRepository{db: db}
}

func (r *postgresReporteMascotaRepository) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	return r.db.WithContext(ctx).Create(reporte).Error
}

func (r *postgresReporteMascotaRepository) FindAll(ctx context.Context) ([]entity.ReporteMascota, error) {
	var reportes []entity.ReporteMascota
	if err := r.db.WithContext(ctx).Find(&reportes).Error; err != nil {
		return nil, err
	}
	return reportes, nil
}

func (r *postgresReporteMascotaRepository) FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	var reporte entity.ReporteMascota
	if err := r.db.WithContext(ctx).First(&reporte, "id_reporte_mascota = ?", id).Error; err != nil {
		return nil, err
	}
	return &reporte, nil
}

func (r *postgresReporteMascotaRepository) Update(ctx context.Context, reporte *entity.ReporteMascota) error {
	return r.db.WithContext(ctx).Save(reporte).Error
}

func (r *postgresReporteMascotaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.ReporteMascota{}, "id_reporte_mascota = ?", id).Error
}
