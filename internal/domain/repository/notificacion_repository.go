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
	FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error)
	GetByID(ctx context.Context, idNotificacion string) (*entity.Notificacion, error)
	MarkAsRead(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	MarkAllAsRead(ctx context.Context, idUsuario string) error
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)
	GetUnreadCountsByUsers(ctx context.Context, idUsuarios []string) (map[string]int64, error)
	SoftDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	HardDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error)
	SoftDeleteAll(ctx context.Context, idUsuario string) error
}
