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
	return r.db.WithContext(ctx).Create(comentario).Error
}

func (r *postgresComentarioRepository) FindByReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error) {
	var comentarios []entity.ComentarioReporte

	// Solo traemos comentarios raíz (sin padre) y cargamos sus respuestas recursivamente
	if err := r.db.WithContext(ctx).
		Where("id_reporte_mascota = ? AND id_comentario_padre IS NULL AND esta_eliminado = false", idReporte).
		Preload("Usuario").
		Preload("Respuestas", "esta_eliminado = false").
		Preload("Respuestas.Usuario").
		Preload("Respuestas.Respuestas", "esta_eliminado = false").
		Preload("Respuestas.Respuestas.Usuario").
		Order("creado_en ASC").
		Find(&comentarios).Error; err != nil {
		return nil, err
	}

	return comentarios, nil
}

func (r *postgresComentarioRepository) FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error) {
	var comentario entity.ComentarioReporte
	if err := r.db.WithContext(ctx).
		Preload("Usuario").
		First(&comentario, "id_comentario = ?", idComentario).Error; err != nil {
		return nil, err
	}
	return &comentario, nil
}

func (r *postgresComentarioRepository) Delete(ctx context.Context, idComentario, idUsuario string) error {
	// Eliminación lógica — solo el autor puede eliminar
	return r.db.WithContext(ctx).
		Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ? AND id_usuario = ?", idComentario, idUsuario).
		Update("esta_eliminado", true).Error
}

func (r *postgresComentarioRepository) DeleteByModerador(ctx context.Context, idComentario string) error {
	return r.db.WithContext(ctx).
		Model(&entity.ComentarioReporte{}).
		Where("id_comentario = ?", idComentario).
		Update("esta_eliminado", true).Error
}
