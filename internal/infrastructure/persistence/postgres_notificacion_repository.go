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
	err := r.db.WithContext(ctx).Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM notificacions
			WHERE id_usuario = ?
			  AND id_actor = ?
			  AND tipo = ?
			  AND id_entidad = ?
			  AND creado_en >= ?
		)
	`, idUsuario, idActor, tipo, idEntidad, since).Scan(&exists).Error
	return exists, err
}

func (r *postgresNotificacionRepository) FindAllByUser(ctx context.Context, idUsuario string, limit, offset int) ([]entity.Notificacion, int64, error) {
	type notifSPResult struct {
		TotalCount     int64     `gorm:"column:total_count"`
		TotalUnreads   int64     `gorm:"column:total_unreads"`
		IDNotificacion string    `gorm:"column:id_notificacion"`
		IDActor        *string   `gorm:"column:id_actor"`
		Tipo           string    `gorm:"column:tipo"`
		Mensaje        string    `gorm:"column:mensaje"`
		EntidadTipo    string    `gorm:"column:entidad_tipo"`
		IDEntidad      *string   `gorm:"column:id_entidad"`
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

	reporteIDSet := make(map[string]struct{})
	for i, res := range results {
		var actorID string
		if res.IDActor != nil {
			actorID = *res.IDActor
		}
		if res.EntidadTipo == entity.NotifEntidadReporte && res.IDEntidad != nil && *res.IDEntidad != "" {
			reporteIDSet[*res.IDEntidad] = struct{}{}
		}
		notificaciones[i] = entity.Notificacion{
			IDNotificacion: res.IDNotificacion,
			IDUsuario:      idUsuario,
			IDActor:        res.IDActor,
			Tipo:           res.Tipo,
			Mensaje:        res.Mensaje,
			EntidadTipo:    res.EntidadTipo,
			IDEntidad:      res.IDEntidad,
			Leido:          res.Leido,
			CreadoEn:       res.CreadoEn,
			Actor: entity.Usuario{
				IDUsuario:  actorID,
				Nombre:     res.ActorNombre,
				FotoPerfil: res.ActorFoto,
			},
		}
	}

	// Batch único para adjuntar la foto principal de cada reporte (elimina N+1 HTTP en móvil)
	if len(reporteIDSet) > 0 {
		reporteIDs := make([]string, 0, len(reporteIDSet))
		for id := range reporteIDSet {
			reporteIDs = append(reporteIDs, id)
		}
		type fotoRow struct {
			IDReporteMascota string `gorm:"column:id_reporte_mascota"`
			URL              string `gorm:"column:url"`
		}
		var rows []fotoRow
		_ = r.db.WithContext(ctx).Raw(`
			SELECT DISTINCT ON (id_reporte_mascota) id_reporte_mascota, url
			FROM imagen_mascota
			WHERE id_reporte_mascota IN ? AND url <> ''
			ORDER BY id_reporte_mascota, es_principal DESC, creado_en ASC
		`, reporteIDs).Scan(&rows).Error

		if len(rows) > 0 {
			fotoByReporte := make(map[string]string, len(rows))
			for _, row := range rows {
				fotoByReporte[row.IDReporteMascota] = row.URL
			}
			for i := range notificaciones {
				if notificaciones[i].IDEntidad != nil {
					if url, ok := fotoByReporte[*notificaciones[i].IDEntidad]; ok {
						notificaciones[i].FotoMascota = url
					}
				}
			}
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

// MarkAsRead marca como leída una notificación verificando propiedad en una sola consulta.
func (r *postgresNotificacionRepository) MarkAsRead(ctx context.Context, idNotificacion, idUsuario string) (bool, error) {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_notificacion = ? AND id_usuario = ? AND esta_eliminado = false", idNotificacion, idUsuario).
		Updates(map[string]interface{}{
			"leido":    true,
			"leido_en": now,
		})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) MarkAllAsRead(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Exec("SELECT fn_marcar_notificaciones_leidas(?)", idUsuario).Error
}

func (r *postgresNotificacionRepository) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM notificacions WHERE id_usuario = ? AND leido = false AND esta_eliminado = false",
		idUsuario,
	).Scan(&count).Error
	return count, err
}

// GetUnreadCountsByUsers obtiene el conteo de no leídas para múltiples usuarios en una sola query.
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
		WHERE id_usuario IN ? AND leido = false AND esta_eliminado = false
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
		Where("id_notificacion = ? AND id_usuario = ? AND esta_eliminado = false", idNotificacion, idUsuario).
		Update("esta_eliminado", true)
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) HardDelete(ctx context.Context, idNotificacion, idUsuario string) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("id_notificacion = ? AND id_usuario = ?", idNotificacion, idUsuario).
		Delete(&entity.Notificacion{})
	return res.RowsAffected > 0, res.Error
}

func (r *postgresNotificacionRepository) SoftDeleteAll(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Model(&entity.Notificacion{}).
		Where("id_usuario = ? AND esta_eliminado = false", idUsuario).
		Update("esta_eliminado", true).Error
}
