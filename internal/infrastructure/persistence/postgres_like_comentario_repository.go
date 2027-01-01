package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"

	"gorm.io/gorm"
)

type postgresLikeComentarioRepository struct {
	db *gorm.DB
}

func NewPostgresLikeComentarioRepository(db *gorm.DB) repository.LikeComentarioRepository {
	return &postgresLikeComentarioRepository{db: db}
}

func (r *postgresLikeComentarioRepository) Toggle(ctx context.Context, idUsuario, idComentario string) (bool, int64, error) {
	var result struct {
		NuevoTotal  int64 `gorm:"column:nuevo_total"`
		EstaLikeado bool  `gorm:"column:esta_likeado"`
	}

	activeOrgID := entity.ActiveOrganizacionIDFromContext(ctx)

	err := r.db.WithContext(ctx).Raw(
		"SELECT nuevo_total, esta_likeado FROM public.fn_toggle_like_comentario(?::uuid, ?::uuid, ?::uuid)",
		idComentario,
		idUsuario,
		nilIfEmpty(activeOrgID),
	).Scan(&result).Error
	if err != nil {
		if strings.Contains(err.Error(), "COMENTARIO_NO_ENCONTRADO") {
			return false, 0, repository.ErrComentarioNoEncontrado
		}
		return false, 0, err
	}

	return result.EstaLikeado, result.NuevoTotal, nil
}

// GetEstado obtiene el total de likes del comentario y si la identidad activa dio like en una sola consulta.
func (r *postgresLikeComentarioRepository) GetEstado(ctx context.Context, idComentario, idUsuario string) (int64, bool, error) {
	activeOrgID := entity.ActiveOrganizacionIDFromContext(ctx)
	if idUsuario == "" && activeOrgID == "" {
		total, err := r.Count(ctx, idComentario)
		return total, false, err
	}

	var res struct {
		Total int64 `gorm:"column:total"`
		Liked bool  `gorm:"column:liked"`
	}

	var err error
	if activeOrgID != "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT
				(SELECT COUNT(*) FROM like_comentarios WHERE id_comentario = ?) AS total,
				EXISTS(SELECT 1 FROM like_comentarios WHERE id_comentario = ? AND id_organizacion = ?) AS liked
		`, idComentario, idComentario, activeOrgID).Scan(&res).Error
	} else {
		err = r.db.WithContext(ctx).Raw(`
			SELECT
				(SELECT COUNT(*) FROM like_comentarios WHERE id_comentario = ?) AS total,
				EXISTS(SELECT 1 FROM like_comentarios WHERE id_comentario = ? AND id_usuario = ? AND id_organizacion IS NULL) AS liked
		`, idComentario, idComentario, idUsuario).Scan(&res).Error
	}

	return res.Total, res.Liked, err
}

func (r *postgresLikeComentarioRepository) Count(ctx context.Context, idComentario string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM like_comentarios WHERE id_comentario = ?",
		idComentario,
	).Scan(&total).Error
	return total, err
}

func (r *postgresLikeComentarioRepository) UsuarioDioLike(ctx context.Context, idUsuario, idComentario string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Raw(
		"SELECT EXISTS(SELECT 1 FROM like_comentarios WHERE id_usuario = ? AND id_comentario = ?)",
		idUsuario,
		idComentario,
	).Scan(&exists).Error
	return exists, err
}
