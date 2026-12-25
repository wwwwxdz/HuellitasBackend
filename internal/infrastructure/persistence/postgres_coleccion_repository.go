package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
	var c entity.Coleccion
	if err := r.db.WithContext(ctx).Where("id_coleccion = ?", idColeccion).First(&c).Error; err != nil {
		return nil, err
	}
	r.cargarMetadata(ctx, &c)
	return &c, nil
}

func (r *postgresColeccionRepository) ListByUsuario(ctx context.Context, idUsuario string, incluirPrivadas bool) ([]entity.Coleccion, error) {
	var colecciones []entity.Coleccion
	q := r.db.WithContext(ctx).Where("id_usuario = ?", idUsuario)
	if !incluirPrivadas {
		q = q.Where("es_privada = false")
	}
	if err := q.Order("actualizado_en DESC").Find(&colecciones).Error; err != nil {
		return nil, err
	}

	if len(colecciones) == 0 {
		return colecciones, nil
	}

	ids := make([]string, len(colecciones))
	for i := range colecciones {
		ids[i] = colecciones[i].IDColeccion
	}

	// 1. Contar reportes activos por colección en una sola consulta agregada
	type conteoRow struct {
		IDColeccion string `gorm:"column:id_coleccion"`
		Total       int64  `gorm:"column:total"`
	}
	var conteos []conteoRow
	r.db.WithContext(ctx).Raw(`
		SELECT gr.id_coleccion, COUNT(*) AS total
		FROM guardado_reportes gr
		JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_coleccion IN ?
		  AND rm.eliminado = 0
		  AND rm.esta_archivado = false
		GROUP BY gr.id_coleccion
	`, ids).Scan(&conteos)

	conteoMap := make(map[string]int64, len(conteos))
	for _, row := range conteos {
		conteoMap[row.IDColeccion] = row.Total
	}

	// 2. Obtener la portada (imagen principal del último reporte activo guardado) en una sola query (sin N+1)
	type portadaRow struct {
		IDColeccion string `gorm:"column:id_coleccion"`
		URL         string `gorm:"column:url"`
	}
	var portadas []portadaRow
	r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (gr.id_coleccion) gr.id_coleccion, im.url
		FROM guardado_reportes gr
		JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
		JOIN imagen_mascota im ON im.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_coleccion IN ?
		  AND rm.eliminado = 0
		  AND rm.esta_archivado = false
		ORDER BY gr.id_coleccion, gr.creado_en DESC, im.es_principal DESC, im.creado_en ASC
	`, ids).Scan(&portadas)

	portadaMap := make(map[string]string, len(portadas))
	for _, row := range portadas {
		portadaMap[row.IDColeccion] = row.URL
	}

	for i := range colecciones {
		colecciones[i].TotalReportes = conteoMap[colecciones[i].IDColeccion]
		colecciones[i].PortadaURL = portadaMap[colecciones[i].IDColeccion]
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

func (r *postgresColeccionRepository) cargarMetadata(ctx context.Context, c *entity.Coleccion) {
	var total int64
	r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM guardado_reportes gr
		JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_coleccion = ?
		  AND rm.eliminado = 0
		  AND rm.esta_archivado = false
	`, c.IDColeccion).Scan(&total)
	c.TotalReportes = total

	var portada string
	r.db.WithContext(ctx).Raw(`
		SELECT im.url
		FROM guardado_reportes gr
		JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
		JOIN imagen_mascota im ON im.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_coleccion = ?
		  AND rm.eliminado = 0
		  AND rm.esta_archivado = false
		ORDER BY gr.creado_en DESC, im.es_principal DESC, im.creado_en ASC
		LIMIT 1
	`, c.IDColeccion).Scan(&portada)
	c.PortadaURL = portada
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

	reporteIDs := make([]string, len(guardados))
	for i := range guardados {
		reporteIDs[i] = guardados[i].IDReporteMascota
	}

	// 1. Batch de conteo de comentarios (1 sola query para toda la página)
	type comentarioCount struct {
		IDReporteMascota string `gorm:"column:id_reporte_mascota"`
		Total            int    `gorm:"column:total"`
	}
	var comCounts []comentarioCount
	r.db.WithContext(ctx).Raw(`
		SELECT id_reporte_mascota, COUNT(*)::INT AS total
		FROM comentario_reportes
		WHERE id_reporte_mascota IN ? AND esta_eliminado = false
		GROUP BY id_reporte_mascota
	`, reporteIDs).Scan(&comCounts)

	comMap := make(map[string]int, len(comCounts))
	for _, c := range comCounts {
		comMap[c.IDReporteMascota] = c.Total
	}

	// 2. Batch de likes del usuario solicitante (1 sola query si está autenticado)
	likedMap := make(map[string]bool)
	if idSolicitante != "" {
		var likedIDs []string
		r.db.WithContext(ctx).Raw(`
			SELECT id_reporte_mascota
			FROM like_reportes
			WHERE id_usuario = ? AND id_reporte_mascota IN ?
		`, idSolicitante, reporteIDs).Scan(&likedIDs)
		for _, id := range likedIDs {
			likedMap[id] = true
		}
	}

	// ReporteMascota.TotalLikes ya viene cargado desde reporte_mascotas (O(1))
	for i := range guardados {
		idRep := guardados[i].IDReporteMascota
		guardados[i].ReporteMascota.TotalComentarios = comMap[idRep]
		guardados[i].ReporteMascota.LikedPorUsuario = likedMap[idRep]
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
