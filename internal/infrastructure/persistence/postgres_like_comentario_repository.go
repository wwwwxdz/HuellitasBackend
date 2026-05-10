package persistence

import (
	"context"
	"mascotas/internal/domain/entity"

	"gorm.io/gorm"
)

type LikeComentarioRepository interface {
	Toggle(ctx context.Context, idUsuario, idComentario string) (liked bool, total int64, err error)
	Count(ctx context.Context, idComentario string) (int64, error)
	UsuarioDioLike(ctx context.Context, idUsuario, idComentario string) (bool, error)
}

type postgresLikeComentarioRepository struct {
	db *gorm.DB
}

func NewPostgresLikeComentarioRepository(db *gorm.DB) LikeComentarioRepository {
	return &postgresLikeComentarioRepository{db: db}
}

func (r *postgresLikeComentarioRepository) Toggle(ctx context.Context, idUsuario, idComentario string) (bool, int64, error) {
	var liked bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		tx.Model(&entity.LikeComentario{}).
			Where("id_usuario = ? AND id_comentario = ?", idUsuario, idComentario).
			Count(&count)

		if count == 0 {
			like := entity.LikeComentario{
				IDUsuario:    idUsuario,
				IDComentario: idComentario,
			}
			if err := tx.Create(&like).Error; err != nil {
				return err
			}
			// Incrementar contador físico
			if err := tx.Model(&entity.ComentarioReporte{}).
				Where("id_comentario = ?", idComentario).
				Update("total_likes", gorm.Expr("total_likes + ?", 1)).Error; err != nil {
				return err
			}
			liked = true
		} else {
			if err := tx.Where("id_usuario = ? AND id_comentario = ?", idUsuario, idComentario).
				Delete(&entity.LikeComentario{}).Error; err != nil {
				return err
			}
			// Decrementar contador físico
			if err := tx.Model(&entity.ComentarioReporte{}).
				Where("id_comentario = ?", idComentario).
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

	total, _ := r.Count(ctx, idComentario)
	return liked, total, nil
}

func (r *postgresLikeComentarioRepository) Count(ctx context.Context, idComentario string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&entity.LikeComentario{}).
		Where("id_comentario = ?", idComentario).
		Count(&total).Error
	return total, err
}

func (r *postgresLikeComentarioRepository) UsuarioDioLike(ctx context.Context, idUsuario, idComentario string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.LikeComentario{}).
		Where("id_usuario = ? AND id_comentario = ?", idUsuario, idComentario).
		Count(&count).Error
	return count > 0, err
}
