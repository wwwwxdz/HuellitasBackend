package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type NotificacionRepository interface {
	Create(ctx context.Context, notificacion *entity.Notificacion) error
	FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error)
	GetByID(ctx context.Context, idNotificacion string) (*entity.Notificacion, error)
	MarkAsRead(ctx context.Context, idNotificacion string) error
	MarkAllAsRead(ctx context.Context, idUsuario string) error
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)
	SoftDelete(ctx context.Context, idNotificacion string) error
	HardDelete(ctx context.Context, idNotificacion string) error
	SoftDeleteAll(ctx context.Context, idUsuario string) error
}
