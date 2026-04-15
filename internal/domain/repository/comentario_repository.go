package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ComentarioRepository interface {
	// Crea un comentario o respuesta
	Create(ctx context.Context, comentario *entity.ComentarioReporte) error
	// Lista comentarios raíz de un reporte (con sus respuestas anidadas)
	FindByReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error)
	// Elimina lógicamente un comentario
	Delete(ctx context.Context, idComentario, idUsuario string) error
}
