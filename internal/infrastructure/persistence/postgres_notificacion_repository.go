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
	type notifSPResult struct {
		TotalCount     int64     `gorm:"column:total_count"`
		TotalUnreads   int64     `gorm:"column:total_unreads"`
		IDNotificacion string    `gorm:"column:id_notificacion"`
		Tipo           string    `gorm:"column:tipo"`
		Mensaje        string    `gorm:"column:mensaje"`
		EntidadTipo    string    `gorm:"column:entidad_tipo"`
		IDEntidad      string    `gorm:"column:id_entidad"`
		Leido          bool      `gorm:"column:leido"`
		CreadoEn       time.Time `gorm:"column:creado_en"`
		ActorNombre    string    `gorm:"column:actor_nombre"`
		ActorFoto      string    `gorm:"column:actor_foto"`
	}

	var results []notifSPResult
	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_notificaciones_usuario(?, ?, ?)", idUsuario, limit, offset).Scan(&results).Error
	if err != nil {
		return nil, 0, err
	}

	if len(results) == 0 {
		return []entity.Notificacion{}, 0, nil
	}

	notificaciones := make([]entity.Notificacion, len(results))
	totalCount := results[0].TotalCount

	for i, res := range results {
		notificaciones[i] = entity.Notificacion{
			IDNotificacion: res.IDNotificacion,
			IDUsuario:      idUsuario,
			Tipo:           res.Tipo,
			Mensaje:        res.Mensaje,
			EntidadTipo:    res.EntidadTipo,
			IDEntidad:      res.IDEntidad,
			Leido:          res.Leido,
			CreadoEn:       res.CreadoEn,
			Actor: entity.Usuario{
				Nombre:     res.ActorNombre,
				FotoPerfil: res.ActorFoto,
			},
		}
	}

	return notificaciones, totalCount, nil
}

func (r *postgresNotificacionRepository) GetByID(ctx context.Context, idNotificacion string) (*entity.Notificacion, error) {
	var n entity.Notificacion
	err := r.db.WithContext(ctx).
		Select("id_notificacion", "id_usuario", "leido", "esta_eliminado").
		First(&n, "id_notificacion = ?", idNotificacion).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *postgresNotificacionRepository) MarkAsRead(ctx context.Context, idNotificacion string) error {
	// El usecase ya hizo GetByID antes de llegar aquí; evitamos la doble consulta
	// llamando al SP directamente con NULL como id_usuario (la SP acepta NULL → marca solo la notif)
	var n entity.Notificacion
	if err := r.db.WithContext(ctx).Select("id_usuario").First(&n, "id_notificacion = ?", idNotificacion).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Exec("SELECT fn_marcar_notificaciones_leidas(?, ?)", n.IDUsuario, idNotificacion).Error
}

func (r *postgresNotificacionRepository) MarkAllAsRead(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Exec("SELECT fn_marcar_notificaciones_leidas(?)", idUsuario).Error
}

func (r *postgresNotificacionRepository) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM notificacions WHERE id_usuario = ? AND leido = ? AND esta_eliminado = ?", idUsuario, false, false).Scan(&count).Error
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

func (r *postgresNotificacionRepository) SoftDeleteAll(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND esta_eliminado = ?", idUsuario, false).
		Update("esta_eliminado", true).Error
}
