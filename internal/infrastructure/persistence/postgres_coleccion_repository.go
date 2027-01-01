package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type coleccionSPRow struct {
	IDColeccion   string    `gorm:"column:id_coleccion"`
	IDUsuario     string    `gorm:"column:id_usuario"`
	Nombre        string    `gorm:"column:nombre"`
	Descripcion   string    `gorm:"column:descripcion"`
	EsPrivada     bool      `gorm:"column:es_privada"`
	CreadoEn      time.Time `gorm:"column:creado_en"`
	ActualizadoEn time.Time `gorm:"column:actualizado_en"`
	TotalReportes int64     `gorm:"column:total_reportes"`
	PortadaURL    string    `gorm:"column:portada_url"`
}

func (row coleccionSPRow) toEntity() entity.Coleccion {
	var desc *string
	if row.Descripcion != "" {
		d := row.Descripcion
		desc = &d
	}
	return entity.Coleccion{
		IDColeccion:   row.IDColeccion,
		IDUsuario:     row.IDUsuario,
		Nombre:        row.Nombre,
		Descripcion:   desc,
		EsPrivada:     row.EsPrivada,
		CreadoEn:      row.CreadoEn,
		ActualizadoEn: row.ActualizadoEn,
		TotalReportes: row.TotalReportes,
		PortadaURL:    row.PortadaURL,
	}
}

type postgresColeccionRepository struct {
	db *gorm.DB
}

func NewPostgresColeccionRepository(db *gorm.DB) repository.ColeccionRepository {
	return &postgresColeccionRepository{db: db}
}

func (r *postgresColeccionRepository) Create(ctx context.Context, coleccion *entity.Coleccion) error {
	return r.db.WithContext(ctx).Create(coleccion).Error
}

func (r *postgresColeccionRepository) GetByID(ctx context.Context, idColeccion string) (*entity.Coleccion, error) {
	var rows []coleccionSPRow
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_colecciones_usuario(NULL, true, ?)",
		idColeccion,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	col := rows[0].toEntity()
	return &col, nil
}

func (r *postgresColeccionRepository) ListByUsuario(ctx context.Context, idUsuario string, incluirPrivadas bool) ([]entity.Coleccion, error) {
	var rows []coleccionSPRow
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_colecciones_usuario(?, ?, NULL)",
		idUsuario,
		incluirPrivadas,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	colecciones := make([]entity.Coleccion, len(rows))
	for i := range rows {
		colecciones[i] = rows[i].toEntity()
	}
	return colecciones, nil
}

func (r *postgresColeccionRepository) Update(ctx context.Context, coleccion *entity.Coleccion) error {
	return r.db.WithContext(ctx).Save(coleccion).Error
}

func (r *postgresColeccionRepository) Delete(ctx context.Context, idColeccion, idUsuario string) error {
	res := r.db.WithContext(ctx).
		Where("id_coleccion = ? AND id_usuario = ?", idColeccion, idUsuario).
		Delete(&entity.Coleccion{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *postgresColeccionRepository) ExistsByUsuarioAndNombre(ctx context.Context, idUsuario, nombre, excluirID string) (bool, error) {
	var count int64
	q := r.db.WithContext(ctx).
		Model(&entity.Coleccion{}).
		Where("id_usuario = ? AND LOWER(nombre) = LOWER(?)", idUsuario, nombre)
	if excluirID != "" {
		q = q.Where("id_coleccion <> ?", excluirID)
	}
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

type postgresGuardadoReporteRepository struct {
	db *gorm.DB
}

func NewPostgresGuardadoReporteRepository(db *gorm.DB) repository.GuardadoReporteRepository {
	return &postgresGuardadoReporteRepository{db: db}
}

func (r *postgresGuardadoReporteRepository) Upsert(ctx context.Context, guardado *entity.GuardadoReporte) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id_usuario"}, {Name: "id_reporte_mascota"}},
			DoUpdates: clause.AssignmentColumns([]string{"id_coleccion"}),
		}).
		Create(guardado).Error
}

func (r *postgresGuardadoReporteRepository) GetByUsuarioAndReporte(ctx context.Context, idUsuario, idReporte string) (*entity.GuardadoReporte, error) {
	var g entity.GuardadoReporte
	err := r.db.WithContext(ctx).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		First(&g).Error
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *postgresGuardadoReporteRepository) UpdateColeccion(ctx context.Context, idUsuario, idReporte string, idColeccion *string) error {
	res := r.db.WithContext(ctx).
		Model(&entity.GuardadoReporte{}).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Update("id_coleccion", idColeccion)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *postgresGuardadoReporteRepository) Delete(ctx context.Context, idUsuario, idReporte string) error {
	res := r.db.WithContext(ctx).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Delete(&entity.GuardadoReporte{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ListByUsuario lista los reportes guardados activos (no eliminados/archivados) sin consultas N+1.
func (r *postgresGuardadoReporteRepository) ListByUsuario(
	ctx context.Context,
	idPropietario, idSolicitante string,
	idColeccion *string,
	soloSinColeccion bool,
	page, limit int,
) ([]entity.GuardadoReporte, int64, error) {
	var guardados []entity.GuardadoReporte
	var total int64

	base := r.db.WithContext(ctx).
		Model(&entity.GuardadoReporte{}).
		Joins("JOIN reporte_mascotas rm ON rm.id_reporte_mascota = guardado_reportes.id_reporte_mascota").
		Where("guardado_reportes.id_usuario = ? AND rm.eliminado = 0 AND rm.esta_archivado = false", idPropietario)

	if soloSinColeccion {
		base = base.Where("guardado_reportes.id_coleccion IS NULL")
	} else if idColeccion != nil && *idColeccion != "" {
		base = base.Where("guardado_reportes.id_coleccion = ?", *idColeccion)
	}

	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []entity.GuardadoReporte{}, 0, nil
	}

	offset := (page - 1) * limit
	err := base.
		Preload("Coleccion").
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Preload("ReporteMascota.Especie").
		Preload("ReporteMascota.Raza").
		Preload("ReporteMascota.Usuario").
		Preload("ReporteMascota.Usuario.Role").
		Order("guardado_reportes.creado_en DESC").
		Offset(offset).
		Limit(limit).
		Find(&guardados).Error
	if err != nil {
		return nil, 0, err
	}

	if len(guardados) == 0 {
		return guardados, total, nil
	}

	// Batch único de likes del usuario solicitante (TotalLikes y TotalComentarios ya vienen O(1) desde reporte_mascotas)
	if idSolicitante != "" {
		reporteIDs := make([]string, len(guardados))
		for i := range guardados {
			reporteIDs[i] = guardados[i].IDReporteMascota
		}
		var likedIDs []string
		r.db.WithContext(ctx).Raw(`
			SELECT id_reporte_mascota
			FROM like_reportes
			WHERE id_usuario = ? AND id_organizacion IS NULL AND id_reporte_mascota IN ?
		`, idSolicitante, reporteIDs).Scan(&likedIDs)

		likedMap := make(map[string]bool, len(likedIDs))
		for _, id := range likedIDs {
			likedMap[id] = true
		}
		for i := range guardados {
			guardados[i].ReporteMascota.LikedPorUsuario = likedMap[guardados[i].IDReporteMascota]
		}
	}

	return guardados, total, nil
}

func (r *postgresGuardadoReporteRepository) CountByUsuario(ctx context.Context, idUsuario string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM guardado_reportes gr
		JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_usuario = ?
		  AND rm.eliminado = 0
		  AND rm.esta_archivado = false
	`, idUsuario).Scan(&total).Error
	return total, err
}
