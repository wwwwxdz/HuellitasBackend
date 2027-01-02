package repository

import (
	"context"
	"mascotas/internal/domain/entity"
	"time"
)

type NotificacionRepository interface {
	Create(ctx context.Context, notificacion *entity.Notificacion) error
	CreateBatch(ctx context.Context, notificaciones []*entity.Notificacion) error
	ExistsRecent(ctx context.Context, idUsuario, idActor, tipo, idEntidad string, since time.Time) (bool, error)
	ExistsRecentForOrg(ctx context.Context, idOrganizacion, idActor, tipo, idEntidad string, since time.Time) (bool, error)
	FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error)
	FindAllByOrganizacion(ctx context.Context, idOrganizacion string, limit, offset int) ([]entity.Notificacion, int64, error)
	GetByID(ctx context.Context, idNotificacion string) (*entity.Notificacion, error)
	MarkAsRead(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	MarkAsReadByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error)
	MarkAllAsRead(ctx context.Context, idUsuario string) error
	MarkAllAsReadByOrganizacion(ctx context.Context, idOrganizacion string) error
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)
	GetUnreadCountByOrganizacion(ctx context.Context, idOrganizacion string) (int64, error)
	GetUnreadCountsByUsers(ctx context.Context, idUsuarios []string) (map[string]int64, error)
	SoftDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	SoftDeleteByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error)
	HardDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	HardDeleteByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error)
	SoftDeleteAll(ctx context.Context, idUsuario string) error
	SoftDeleteAllByOrganizacion(ctx context.Context, idOrganizacion string) error
}
