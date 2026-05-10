package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresNotificacionRepository struct {
	db *gorm.DB
}

func NewPostgresNotificacionRepository(db *gorm.DB) repository.NotificacionRepository {
	return &postgresNotificacionRepository{db: db}
}

func (r *postgresNotificacionRepository) Create(ctx context.Context, n *entity.Notificacion) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *postgresNotificacionRepository) FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error) {
	notificaciones := make([]entity.Notificacion, 0)
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND esta_eliminado = ?", idUsuario, false)

	if err := query.Count(&total).Error; err != nil {
		return notificaciones, 0, err
	}

	err := query.Preload("Actor").Order("creado_en DESC").Limit(limit).Offset(offset).Find(&notificaciones).Error
	return notificaciones, total, err
}

func (r *postgresNotificacionRepository) MarkAsRead(ctx context.Context, idNotificacion string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ?", idNotificacion).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": &now,
		}).Error
}

func (r *postgresNotificacionRepository) MarkAllAsRead(ctx context.Context, idUsuario string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND leido = ?", idUsuario, false).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": &now,
		}).Error
}

func (r *postgresNotificacionRepository) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND leido = ? AND esta_eliminado = ?", idUsuario, false, false).
		Count(&count).Error
	return count, err
}

func (r *postgresNotificacionRepository) SoftDelete(ctx context.Context, idNotificacion string) error {
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ?", idNotificacion).
		Update("esta_eliminado", true).Error
}

func (r *postgresNotificacionRepository) HardDelete(ctx context.Context, idNotificacion string) error {
	return r.db.WithContext(ctx).Where("id_notificacion = ?", idNotificacion).Delete(&entity.Notificacion{}).Error
}
