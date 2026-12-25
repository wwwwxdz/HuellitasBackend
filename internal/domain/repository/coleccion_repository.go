package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// ColeccionRepository define las operaciones de persistencia para colecciones de usuarios.
type ColeccionRepository interface {
	Create(ctx context.Context, coleccion *entity.Coleccion) error
	GetByID(ctx context.Context, idColeccion string) (*entity.Coleccion, error)
	ListByUsuario(ctx context.Context, idUsuario string, incluirPrivadas bool) ([]entity.Coleccion, error)
	Update(ctx context.Context, coleccion *entity.Coleccion) error
	Delete(ctx context.Context, idColeccion, idUsuario string) error
	ExistsByUsuarioAndNombre(ctx context.Context, idUsuario, nombre, excluirID string) (bool, error)
}

// GuardadoReporteRepository define las operaciones de persistencia para reportes guardados y su asignación a colecciones.
type GuardadoReporteRepository interface {
	Upsert(ctx context.Context, guardado *entity.GuardadoReporte) error
	GetByUsuarioAndReporte(ctx context.Context, idUsuario, idReporte string) (*entity.GuardadoReporte, error)
	UpdateColeccion(ctx context.Context, idUsuario, idReporte string, idColeccion *string) error
	Delete(ctx context.Context, idUsuario, idReporte string) error
	ListByUsuario(ctx context.Context, idPropietario, idSolicitante string, idColeccion *string, soloSinColeccion bool, page, limit int) ([]entity.GuardadoReporte, int64, error)
	CountByUsuario(ctx context.Context, idUsuario string) (int64, error)
}
