package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresComentarioRepository struct {
	db *gorm.DB
}

func NewPostgresComentarioRepository(db *gorm.DB) repository.ComentarioRepository {
	return &postgresComentarioRepository{db: db}
}

func (r *postgresComentarioRepository) Create(ctx context.Context, comentario *entity.ComentarioReporte) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Crear el comentario
		if err := tx.Create(comentario).Error; err != nil {
			return err
		}

		// 2. Actualizar contador físico en el reporte basado en el conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}

func (r *postgresComentarioRepository) FindByReporte(ctx context.Context, idReporte, idUsuario string) ([]entity.ComentarioReporte, error) {
	var comentarios []entity.ComentarioReporte

	// Scope para inyectar subconsultas de likes
	withLikes := func(db *gorm.DB) *gorm.DB {
		likedQuery := "false"
		args := []interface{}{}

		if idUsuario != "" {
			likedQuery = "COALESCE((SELECT EXISTS (SELECT 1 FROM like_comentarios WHERE like_comentarios.id_comentario = comentario_reportes.id_comentario AND like_comentarios.id_usuario = ?::uuid)), false)"
			args = append(args, idUsuario)
		}

		return db.Select("comentario_reportes.*, "+
			likedQuery+" as is_liked, "+
			"(SELECT COUNT(*) FROM like_comentarios WHERE like_comentarios.id_comentario = comentario_reportes.id_comentario) as total_likes",
			args...)
	}

	if err := r.db.WithContext(ctx).
		Scopes(withLikes).
		Where("id_reporte_mascota = ? AND id_comentario_padre IS NULL AND esta_eliminado = false", idReporte).
		Preload("Usuario").
		Preload("Respuestas", func(db *gorm.DB) *gorm.DB {
			return db.Scopes(withLikes).Where("esta_eliminado = false").Order("creado_en ASC")
		}).
		Preload("Respuestas.Usuario").
		Preload("Respuestas.Respuestas", func(db *gorm.DB) *gorm.DB {
			return db.Scopes(withLikes).Where("esta_eliminado = false").Order("creado_en ASC")
		}).
		Preload("Respuestas.Respuestas.Usuario").
		Order("creado_en DESC").
		Find(&comentarios).Error; err != nil {
		return nil, err
	}

	return comentarios, nil
}

func (r *postgresComentarioRepository) FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error) {
	var comentario entity.ComentarioReporte
	if err := r.db.WithContext(ctx).
		Select("*, (SELECT COUNT(*) FROM like_comentarios WHERE like_comentarios.id_comentario = comentario_reportes.id_comentario) as total_likes").
		Preload("Usuario").
		First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
		return nil, err
	}
	return &comentario, nil
}

func (r *postgresComentarioRepository) IncrementarLikes(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ?", idComentario).
		Update("total_likes", gorm.Expr("total_likes + ?", 1)).Error
}

func (r *postgresComentarioRepository) DecrementarLikes(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ?", idComentario).
		Update("total_likes", gorm.Expr("total_likes - ?", 1)).Error
}

func (r *postgresComentarioRepository) Delete(ctx context.Context, idComentario, idUsuario string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comentario entity.ComentarioReporte
		if err := tx.Select("id_reporte_mascota").First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
			return err
		}

		// Eliminación lógica — solo el autor puede eliminar
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_comentario = ? AND id_usuario = ?", idComentario, idUsuario).
			Update("esta_eliminado", true).Error; err != nil {
			return err
		}

		// Actualizar contador físico basado en conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}

func (r *postgresComentarioRepository) DeleteByModerador(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comentario entity.ComentarioReporte
		if err := tx.Select("id_reporte_mascota").First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
			return err
		}

		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_comentario = ?", idComentario).
			Update("esta_eliminado", true).Error; err != nil {
			return err
		}

		// Actualizar contador físico basado en conteo real
		var actualTotal int64
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", comentario.IDReporteMascota).
			Count(&actualTotal).Error; err != nil {
			return err
		}

		return tx.Model(&entity.ReporteMascota{}).
			Where("id_reporte_mascota = ?", comentario.IDReporteMascota).
			Update("total_comentarios", actualTotal).Error
	})
}
