package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresLikeRepository struct {
	db *gorm.DB
}

func NewPostgresLikeRepository(db *gorm.DB) repository.LikeRepository {
	return &postgresLikeRepository{db: db}
}

// Toggle da o quita el like. Devuelve si quedó con like y el total actual.
func (r *postgresLikeRepository) Toggle(ctx context.Context, idUsuario, idReporte string) (bool, int64, error) {
	var like entity.LikeReporte
	err := r.db.WithContext(ctx).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		First(&like).Error

	if err == gorm.ErrRecordNotFound {
		// No existe → dar like
		like = entity.LikeReporte{
			IDUsuario:        idUsuario,
			IDReporteMascota: idReporte,
		}
		if err := r.db.WithContext(ctx).Create(&like).Error; err != nil {
			return false, 0, err
		}
		total, _ := r.Count(ctx, idReporte)
		return true, total, nil
	}
	if err != nil {
		return false, 0, err
	}

	// Existe → quitar like
	if err := r.db.WithContext(ctx).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Delete(&entity.LikeReporte{}).Error; err != nil {
		return false, 0, err
	}
	total, _ := r.Count(ctx, idReporte)
	return false, total, nil
}

func (r *postgresLikeRepository) Count(ctx context.Context, idReporte string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
		Where("id_reporte_mascota = ?", idReporte).
		Count(&total).Error
	return total, err
}

func (r *postgresLikeRepository) UsuarioDioLike(ctx context.Context, idUsuario, idReporte string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Count(&count).Error
	return count > 0, err
}

func (r *postgresLikeRepository) LikesPorUsuario(ctx context.Context, idUsuario string) ([]entity.LikeReporte, error) {
	var likes []entity.LikeReporte
	err := r.db.WithContext(ctx).
		Where("id_usuario = ?", idUsuario).
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Order("creado_en DESC").
		Find(&likes).Error
	return likes, err
}
