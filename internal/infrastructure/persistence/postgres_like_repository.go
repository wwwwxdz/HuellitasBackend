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

// Toggle da o quita el like de forma atómica. Devuelve si quedó con like y el total actual.
func (r *postgresLikeRepository) Toggle(ctx context.Context, idUsuario, idReporte string) (bool, int64, error) {
	var totalLikes int64
	var likedPorUsuario bool

	row := r.db.WithContext(ctx).Raw(
		"SELECT nuevo_total, esta_likeado FROM public.fn_toggle_like_reporte(?, ?)",
		idReporte,
		idUsuario,
	).Row()

	if err := row.Scan(&totalLikes, &likedPorUsuario); err != nil {
		return false, 0, err
	}

	return likedPorUsuario, totalLikes, nil
}

// GetEstado obtiene en una sola consulta el total de likes (O(1) desde reporte_mascotas)
// y si el usuario autenticado/consultado dio like.
func (r *postgresLikeRepository) GetEstado(ctx context.Context, idReporte, idUsuario string) (int64, bool, error) {
	if idUsuario == "" {
		total, err := r.Count(ctx, idReporte)
		return total, false, err
	}

	var res struct {
		Total int64 `gorm:"column:total"`
		Liked bool  `gorm:"column:liked"`
	}

	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COALESCE((SELECT total_likes FROM reporte_mascotas WHERE id_reporte_mascota = ?), 0) AS total,
			EXISTS(SELECT 1 FROM like_reportes WHERE id_reporte_mascota = ? AND id_usuario = ?) AS liked
	`, idReporte, idReporte, idUsuario).Scan(&res).Error

	return res.Total, res.Liked, err
}

func (r *postgresLikeRepository) Count(ctx context.Context, idReporte string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT COALESCE(total_likes, 0) FROM reporte_mascotas WHERE id_reporte_mascota = ?",
		idReporte,
	).Scan(&total).Error
	return total, err
}

func (r *postgresLikeRepository) UsuarioDioLike(ctx context.Context, idUsuario, idReporte string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Raw(
		"SELECT EXISTS(SELECT 1 FROM like_reportes WHERE id_usuario = ? AND id_reporte_mascota = ?)",
		idUsuario,
		idReporte,
	).Scan(&exists).Error
	return exists, err
}

// LikesPorUsuario lista de forma paginada los likes del usuario sin consultas N+1.
func (r *postgresLikeRepository) LikesPorUsuario(ctx context.Context, idUsuario string, limit, offset int) ([]entity.LikeReporte, int64, error) {
	var total int64
	baseQuery := r.db.WithContext(ctx).
		Model(&entity.LikeReporte{}).
		Joins("JOIN reporte_mascotas rm ON rm.id_reporte_mascota = like_reportes.id_reporte_mascota").
		Where("like_reportes.id_usuario = ? AND rm.eliminado = 0 AND rm.esta_archivado = false", idUsuario)

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []entity.LikeReporte{}, 0, nil
	}

	var likes []entity.LikeReporte
	if err := r.db.WithContext(ctx).
		Joins("JOIN reporte_mascotas rm ON rm.id_reporte_mascota = like_reportes.id_reporte_mascota").
		Where("like_reportes.id_usuario = ? AND rm.eliminado = 0 AND rm.esta_archivado = false", idUsuario).
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Preload("ReporteMascota.Especie").
		Preload("ReporteMascota.Raza").
		Preload("ReporteMascota.Usuario").
		Order("like_reportes.creado_en DESC").
		Limit(limit).
		Offset(offset).
		Find(&likes).Error; err != nil {
		return nil, 0, err
	}

	if len(likes) == 0 {
		return likes, total, nil
	}

	// Batch único para conteo de comentarios de los reportes de esta página (evita N+1)
	reporteIDs := make([]string, len(likes))
	for i := range likes {
		reporteIDs[i] = likes[i].IDReporteMascota
	}

	type comentarioCount struct {
		IDReporteMascota string `gorm:"column:id_reporte_mascota"`
		Total            int    `gorm:"column:total"`
	}
	var counts []comentarioCount
	_ = r.db.WithContext(ctx).Raw(`
		SELECT id_reporte_mascota, COUNT(*)::INT AS total
		FROM comentario_reportes
		WHERE id_reporte_mascota IN ? AND esta_eliminado = false
		GROUP BY id_reporte_mascota
	`, reporteIDs).Scan(&counts).Error

	comentariosPorReporte := make(map[string]int, len(counts))
	for _, c := range counts {
		comentariosPorReporte[c.IDReporteMascota] = c.Total
	}

	for i := range likes {
		likes[i].ReporteMascota.TotalComentarios = comentariosPorReporte[likes[i].IDReporteMascota]
		likes[i].ReporteMascota.LikedPorUsuario = true
	}

	return likes, total, nil
}
