package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// OrganizacionPublicFilter agrupa los criterios opcionales del directorio público de aliados.
type OrganizacionPublicFilter struct {
	Tipo      string
	Ubicacion string
	Lat       *float64
	Lng       *float64
	RadioKm   *float64
	Page      int
	Limit     int
}

type OrganizacionRepository interface {
	CreateWithOwner(ctx context.Context, org *entity.Organizacion, owner *entity.OrganizacionMiembro) error
	GetByID(ctx context.Context, idOrganizacion string) (*entity.Organizacion, error)
	GetApprovedForMember(ctx context.Context, idOrganizacion, idUsuario string) (*entity.Organizacion, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Organizacion, error)
	ExistsSlug(ctx context.Context, slug string) (bool, error)
	CountPendientesByUsuario(ctx context.Context, idUsuario string) (int64, error)
	CountActivasByUsuario(ctx context.Context, idUsuario string) (int64, error)
	ListByUsuario(ctx context.Context, idUsuario string) ([]entity.Organizacion, error)
	ListPublicas(ctx context.Context, filter OrganizacionPublicFilter) ([]entity.Organizacion, int64, error)
	ListAdmin(ctx context.Context, estado string, page, limit int) ([]entity.Organizacion, int64, error)
	Update(ctx context.Context, org *entity.Organizacion) error

	GetMiembro(ctx context.Context, idOrganizacion, idUsuario string) (*entity.OrganizacionMiembro, error)
	ListMiembros(ctx context.Context, idOrganizacion string) ([]entity.OrganizacionMiembro, error)
	UpsertMiembro(ctx context.Context, miembro *entity.OrganizacionMiembro) error
	RemoveMiembro(ctx context.Context, idOrganizacion, idUsuario string) error
	TransferirPropiedadTx(ctx context.Context, idOrganizacion, idOwnerActual, idNuevoOwner string) error

	CreateInvitacion(ctx context.Context, inv *entity.OrganizacionInvitacion) error
	GetInvitacionByID(ctx context.Context, idInvitacion string) (*entity.OrganizacionInvitacion, error)
	GetInvitacionPendiente(ctx context.Context, idOrganizacion, idUsuario string) (*entity.OrganizacionInvitacion, error)
	ListInvitacionesByOrganizacion(ctx context.Context, idOrganizacion string) ([]entity.OrganizacionInvitacion, error)
	ListInvitacionesPendientesByUsuario(ctx context.Context, idUsuario string) ([]entity.OrganizacionInvitacion, error)
	UpdateInvitacionEstado(ctx context.Context, idInvitacion, estado string) error
	AceptarInvitacionTx(ctx context.Context, inv *entity.OrganizacionInvitacion, miembro *entity.OrganizacionMiembro) error
}
