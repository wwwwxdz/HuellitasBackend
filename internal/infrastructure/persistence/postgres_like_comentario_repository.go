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
	var result struct {
		NuevoTotal  int64 `gorm:"column:nuevo_total"`
		EstaLikeado bool  `gorm:"column:esta_likeado"`
	}

	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_toggle_like_comentario(?, ?)",
		idComentario,
		idUsuario,
	).Scan(&result).Error

	if err != nil {
		return false, 0, err
	}

	return result.EstaLikeado, result.NuevoTotal, nil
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
