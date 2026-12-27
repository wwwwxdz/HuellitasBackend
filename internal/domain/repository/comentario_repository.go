package repository

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
)

var (
	ErrComentarioNoEncontrado = errors.New("comentario no encontrado o sin permiso para eliminar")
)

type ComentarioRepository interface {
	Create(ctx context.Context, comentario *entity.ComentarioReporte) error
	FindByReporte(ctx context.Context, idReporte, idUsuario string, limit, offset int) ([]entity.ComentarioReporte, int64, error)
	FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error)
	Delete(ctx context.Context, idReporte, idComentario, idUsuario string) error
	// DeleteByModerador elimina lógicamente un comentario sin verificar el autor (uso exclusivo de moderadores).
	DeleteByModerador(ctx context.Context, idComentario string) error
	// DeleteByModeradorEnReporte elimina lógicamente un comentario validando que pertenezca al reporte indicado.
	DeleteByModeradorEnReporte(ctx context.Context, idReporte, idComentario string) error
}
