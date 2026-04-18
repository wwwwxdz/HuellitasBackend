package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ComentarioRepository interface {
	Create(ctx context.Context, comentario *entity.ComentarioReporte) error
	FindByReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error)
	FindByID(ctx context.Context, idComentario string) (*entity.ComentarioReporte, error)
	Delete(ctx context.Context, idComentario, idUsuario string) error
}
