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
	var liked bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		tx.Model(&entity.LikeReporte{}).
			Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
			Count(&count)

		if count == 0 {
			// No existe → dar like
			like := entity.LikeReporte{
				IDUsuario:        idUsuario,
				IDReporteMascota: idReporte,
			}
			if err := tx.Create(&like).Error; err != nil {
				return err
			}
			// Incrementar contador físico en el reporte
			if err := tx.Model(&entity.ReporteMascota{}).
				Where("id_reporte_mascota = ?", idReporte).
				Update("total_likes", gorm.Expr("total_likes + ?", 1)).Error; err != nil {
				return err
			}
			liked = true
		} else {
			// Existe → quitar like
			if err := tx.Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
				Delete(&entity.LikeReporte{}).Error; err != nil {
				return err
			}
			// Decrementar contador físico en el reporte
			if err := tx.Model(&entity.ReporteMascota{}).
				Where("id_reporte_mascota = ?", idReporte).
				Update("total_likes", gorm.Expr("total_likes - ?", 1)).Error; err != nil {
				return err
			}
			liked = false
		}
		return nil
	})

	if err != nil {
		return false, 0, err
	}

	total, _ := r.Count(ctx, idReporte)
	return liked, total, nil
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
