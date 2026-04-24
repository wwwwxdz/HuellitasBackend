package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type AmistadRepository interface {
	Crear(ctx context.Context, a *entity.Amistad) error
	GetByID(ctx context.Context, id string) (*entity.Amistad, error)
	GetEntreDosUsuarios(ctx context.Context, idUsuarioA, idUsuarioB string) (*entity.Amistad, error)
	GetSolicitudesRecibidas(ctx context.Context, idReceptor string) ([]entity.Amistad, error)
	GetSolicitudesEnviadas(ctx context.Context, idSolicitante string) ([]entity.Amistad, error)
	GetAmigos(ctx context.Context, idUsuario string) ([]entity.Amistad, error)
	ActualizarEstado(ctx context.Context, id string, estado entity.EstadoAmistad) error
	Eliminar(ctx context.Context, id string) error
}
