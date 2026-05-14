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
	var result struct {
		NuevoTotal  int64 `gorm:"column:nuevo_total"`
		EstaLikeado bool  `gorm:"column:esta_likeado"`
	}

	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_toggle_like_reporte(?, ?)",
		idReporte,
		idUsuario,
	).Scan(&result).Error

	if err != nil {
		return false, 0, err
	}

	return result.EstaLikeado, result.NuevoTotal, nil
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
	if err := r.db.WithContext(ctx).
		Where("id_usuario = ?", idUsuario).
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Order("creado_en DESC").
		Find(&likes).Error; err != nil {
		return nil, err
	}

	// Agregar conteos a cada reporte
	for i := range likes {
		idReporte := likes[i].IDReporteMascota

		var totalLikes int64
		r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
			Where("id_reporte_mascota = ?", idReporte).
			Count(&totalLikes)
		likes[i].ReporteMascota.TotalLikes = int(totalLikes)

		var totalComentarios int64
		r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", idReporte).
			Count(&totalComentarios)
		likes[i].ReporteMascota.TotalComentarios = int(totalComentarios)
	}

	return likes, nil
}
