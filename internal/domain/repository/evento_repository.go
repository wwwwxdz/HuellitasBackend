package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type EventoFilter struct {
	IDOrganizacion string
	Tipo           string
	Ubicacion      string
	SoloProximos   bool
	IncluirTodos   bool // Para que un miembro vea también borradores/finalizados/cancelados de su org
	Page           int
	Limit          int
}

type EventoAdminFilter struct {
	Estado            string // publicado | finalizado | cancelado | borrador | eliminado | ""
	Tipo              string
	Busqueda          string
	IncluirEliminados bool
	Page              int
	Limit             int
}

type EventoRepository interface {
	Create(ctx context.Context, evento *entity.EventoOrganizacion) error
	CreateWithHistorial(ctx context.Context, evento *entity.EventoOrganizacion, historial *entity.HistorialEventoOrganizacion) error
	GetByID(ctx context.Context, idEvento string) (*entity.EventoOrganizacion, error)
	GetByIDIncludingDeleted(ctx context.Context, idEvento string) (*entity.EventoOrganizacion, error)
	List(ctx context.Context, filter EventoFilter) ([]entity.EventoOrganizacion, int64, error)
	ListAdmin(ctx context.Context, filter EventoAdminFilter) ([]entity.EventoOrganizacion, int64, error)
	Update(ctx context.Context, evento *entity.EventoOrganizacion) error
	UpdateWithHistorial(ctx context.Context, evento *entity.EventoOrganizacion, historial *entity.HistorialEventoOrganizacion) error
	SoftDelete(ctx context.Context, idEvento string) error
	SoftDeleteWithHistorial(ctx context.Context, idEvento string, historial *entity.HistorialEventoOrganizacion) error

	CreateHistorial(ctx context.Context, item *entity.HistorialEventoOrganizacion) error
	ListHistorial(ctx context.Context, idEvento string) ([]entity.HistorialEventoOrganizacion, error)
}
