package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

const notificacionBatchSize = 200

type postgresNotificacionRepository struct {
	db *gorm.DB
}

func NewPostgresNotificacionRepository(db *gorm.DB) repository.NotificacionRepository {
	return &postgresNotificacionRepository{db: db}
}

func (r *postgresNotificacionRepository) Create(ctx context.Context, n *entity.Notificacion) error {
	return r.db.WithContext(ctx).Create(n).Error
}

func (r *postgresNotificacionRepository) CreateBatch(ctx context.Context, notificaciones []*entity.Notificacion) error {
	if len(notificaciones) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(notificaciones, notificacionBatchSize).Error
}

func (r *postgresNotificacionRepository) ExistsRecent(ctx context.Context, idUsuario, idActor, tipo, idEntidad string, since time.Time) (bool, error) {
	var exists bool
	var err error
	if idActor == "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM notificacions
				WHERE id_usuario = ?
				  AND id_organizacion IS NULL
				  AND id_actor IS NULL
				  AND tipo = ?
				  AND id_entidad = ?
				  AND creado_en >= ?
			)
		`, idUsuario, tipo, idEntidad, since).Scan(&exists).Error
		return exists, err
	}
	err = r.db.WithContext(ctx).Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM notificacions
			WHERE id_usuario = ?
			  AND id_organizacion IS NULL
			  AND id_actor = ?
			  AND tipo = ?
			  AND id_entidad = ?
			  AND creado_en >= ?
		)
	`, idUsuario, idActor, tipo, idEntidad, since).Scan(&exists).Error
	return exists, err
}

func (r *postgresNotificacionRepository) ExistsRecentForOrg(ctx context.Context, idOrganizacion, idActor, tipo, idEntidad string, since time.Time) (bool, error) {
	var exists bool
	var err error
	if idActor == "" {
		err = r.db.WithContext(ctx).Raw(`
			SELECT EXISTS(
				SELECT 1
				FROM notificacions
				WHERE id_organizacion = ?
				  AND id_actor IS NULL
				  AND tipo = ?
				  AND id_entidad = ?
				  AND creado_en >= ?
			)
		`, idOrganizacion, tipo, idEntidad, since).Scan(&exists).Error
		return exists, err
	}
	err = r.db.WithContext(ctx).Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM notificacions
			WHERE id_organizacion = ?
			  AND id_actor = ?
			  AND tipo = ?
			  AND id_entidad = ?
			  AND creado_en >= ?
		)
	`, idOrganizacion, idActor, tipo, idEntidad, since).Scan(&exists).Error
	return exists, err
}

type notifRowResult struct {
	TotalCount     int64     `gorm:"column:total_count"`
	IDNotificacion string    `gorm:"column:id_notificacion"`
	IDUsuario      string    `gorm:"column:id_usuario"`
	IDOrganizacion *string   `gorm:"column:id_organizacion"`
	IDActor        *string   `gorm:"column:id_actor"`
	Tipo           string    `gorm:"column:tipo"`
	Mensaje        string    `gorm:"column:mensaje"`
	EntidadTipo    string    `gorm:"column:entidad_tipo"`
	IDEntidad      *string   `gorm:"column:id_entidad"`
	Leido          bool      `gorm:"column:leido"`
	CreadoEn       time.Time `gorm:"column:creado_en"`
	ActorNombre    string    `gorm:"column:actor_nombre"`
	ActorFoto      string    `gorm:"column:actor_foto"`
	FotoMascota    string    `gorm:"column:foto_mascota"`
}

func mapNotifRows(rows []notifRowResult) ([]entity.Notificacion, int64) {
	if len(rows) == 0 {
		return []entity.Notificacion{}, 0
	}
	notificaciones := make([]entity.Notificacion, len(rows))
	totalCount := rows[0].TotalCount

	for i, res := range rows {
		var actorID string
		if res.IDActor != nil {
			actorID = *res.IDActor
		}
		notificaciones[i] = entity.Notificacion{
			IDNotificacion: res.IDNotificacion,
			IDUsuario:      res.IDUsuario,
			IDOrganizacion: res.IDOrganizacion,
			IDActor:        res.IDActor,
			Tipo:           res.Tipo,
			Mensaje:        res.Mensaje,
			EntidadTipo:    res.EntidadTipo,
			IDEntidad:      res.IDEntidad,
			Leido:          res.Leido,
			CreadoEn:       res.CreadoEn,
			FotoMascota:    res.FotoMascota,
			Actor: entity.Usuario{
				IDUsuario:  actorID,
				Nombre:     res.ActorNombre,
				FotoPerfil: res.ActorFoto,
			},
		}
	}
	return notificaciones, totalCount
}

const notifSelectQueryBase = `
	SELECT
		COUNT(*) OVER() AS total_count,
		n.id_notificacion,
		n.id_usuario,
		n.id_organizacion,
		n.id_actor,
		n.tipo,
		n.mensaje,
		COALESCE(n.entidad_tipo, '') AS entidad_tipo,
		n.id_entidad,
		n.leido,
		n.creado_en,
		COALESCE(u.nombre, '') AS actor_nombre,
		COALESCE(u.foto_perfil, '') AS actor_foto,
		COALESCE(
			CASE
				WHEN UPPER(COALESCE(n.entidad_tipo, '')) = 'REPORTE' AND n.id_entidad IS NOT NULL THEN (
					SELECT im.url
					FROM imagen_mascotas im
					WHERE im.id_reporte_mascota = n.id_entidad
					ORDER BY im.es_principal DESC, im.orden ASC
					LIMIT 1
				)
				ELSE ''
			END,
			''
		) AS foto_mascota
	FROM notificacions n
	LEFT JOIN usuarios u ON u.id_usuario = n.id_actor
`

func (r *postgresNotificacionRepository) FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error) {
	var rows []notifRowResult
	err := r.db.WithContext(ctx).Raw(
		notifSelectQueryBase+`
		WHERE n.id_usuario = ?
		  AND n.id_organizacion IS NULL
		  AND n.esta_eliminado = false
		ORDER BY n.creado_en DESC
		LIMIT ? OFFSET ?`,
		idUsuario, limit, offset,
	).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	notifs, total := mapNotifRows(rows)
	return notifs, total, nil
}

func (r *postgresNotificacionRepository) FindAllByOrganizacion(ctx context.Context, idOrganizacion string, limit, offset int) ([]entity.Notificacion, int64, error) {
	var rows []notifRowResult
	err := r.db.WithContext(ctx).Raw(
		notifSelectQueryBase+`
		WHERE n.id_organizacion = ?
		  AND n.esta_eliminado = false
		ORDER BY n.creado_en DESC
		LIMIT ? OFFSET ?`,
		idOrganizacion, limit, offset,
	).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	notifs, total := mapNotifRows(rows)
	return notifs, total, nil
}

func (r *postgresNotificacionRepository) GetByID(ctx context.Context, idNotificacion string) (*entity.Notificacion, error) {
	var n entity.Notificacion
	err := r.db.WithContext(ctx).
		Select("id_notificacion", "id_usuario", "id_organizacion", "leido", "esta_eliminado").
		First(&n, "id_notificacion = ?", idNotificacion).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *postgresNotificacionRepository) MarkAsRead(ctx context.Context, idNotificacion, idUsuario string) (bool, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ? AND id_usuario = ? AND id_organizacion IS NULL AND esta_eliminado = false", idNotificacion, idUsuario).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": now,
		})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) MarkAsReadByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ? AND id_organizacion = ? AND esta_eliminado = false", idNotificacion, idOrganizacion).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": now,
		})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) MarkAllAsRead(ctx context.Context, idUsuario string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND id_organizacion IS NULL AND leido = false AND esta_eliminado = false", idUsuario).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": now,
		}).Error
}

func (r *postgresNotificacionRepository) MarkAllAsReadByOrganizacion(ctx context.Context, idOrganizacion string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_organizacion = ? AND leido = false AND esta_eliminado = false", idOrganizacion).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": now,
		}).Error
}

func (r *postgresNotificacionRepository) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM notificacions WHERE id_usuario = ? AND id_organizacion IS NULL AND leido = false AND esta_eliminado = false",
		idUsuario,
	).Scan(&count).Error
	return count, err
}

func (r *postgresNotificacionRepository) GetUnreadCountByOrganizacion(ctx context.Context, idOrganizacion string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM notificacions WHERE id_organizacion = ? AND leido = false AND esta_eliminado = false",
		idOrganizacion,
	).Scan(&count).Error
	return count, err
}

func (r *postgresNotificacionRepository) GetUnreadCountsByUsers(ctx context.Context, idUsuarios []string) (map[string]int64, error) {
	counts := make(map[string]int64, len(idUsuarios))
	if len(idUsuarios) == 0 {
		return counts, nil
	}

	type rowCount struct {
		IDUsuario string `gorm:"column:id_usuario"`
		Total     int64  `gorm:"column:total"`
	}
	var rows []rowCount
	err := r.db.WithContext(ctx).Raw(`
		SELECT id_usuario, COUNT(*) AS total
		FROM notificacions
		WHERE id_usuario IN ? AND id_organizacion IS NULL AND leido = false AND esta_eliminado = false
		GROUP BY id_usuario
	`, idUsuarios).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		counts[row.IDUsuario] = row.Total
	}
	return counts, nil
}

func (r *postgresNotificacionRepository) SoftDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error) {
	res := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ? AND id_usuario = ? AND id_organizacion IS NULL AND esta_eliminado = false", idNotificacion, idUsuario).
		Update("esta_eliminado", true)
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) SoftDeleteByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error) {
	res := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ? AND id_organizacion = ? AND esta_eliminado = false", idNotificacion, idOrganizacion).
		Update("esta_eliminado", true)
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) HardDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("id_notificacion = ? AND id_usuario = ? AND id_organizacion IS NULL", idNotificacion, idUsuario).
		Delete(&entity.Notificacion{})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) HardDeleteByOrganizacion(ctx context.Context, idNotificacion, idOrganizacion string) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("id_notificacion = ? AND id_organizacion = ?", idNotificacion, idOrganizacion).
		Delete(&entity.Notificacion{})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) SoftDeleteAll(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND id_organizacion IS NULL AND esta_eliminado = false", idUsuario).
		Update("esta_eliminado", true).Error
}

func (r *postgresNotificacionRepository) SoftDeleteAllByOrganizacion(ctx context.Context, idOrganizacion string) error {
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_organizacion = ? AND esta_eliminado = false", idOrganizacion).
		Update("esta_eliminado", true).Error
}
