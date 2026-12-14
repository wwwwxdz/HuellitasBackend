package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ComentarioRepository interface {
	Create(ctx context.Context, comentario *entity.ComentarioReporte) error
	FindByReporte(ctx context.Context, idReporte, idUsuario string) ([]entity.ComentarioReporte, error)
	FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error)
	Delete(ctx context.Context, idComentario, idUsuario string) error
	// DeleteByModerador elimina lógicamente un comentario sin verificar el autor (uso exclusivo de moderadores).
	DeleteByModerador(ctx context.Context, idComentario string) error
	IncrementarLikes(ctx context.Context, idComentario string) error
	DecrementarLikes(ctx context.Context, idComentario string) error
}
