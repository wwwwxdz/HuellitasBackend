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

	// Contar reportes por colección en una sola consulta agregada
	type conteoRow struct {
		IDColeccion string
		Total       int64
	}
	var conteos []conteoRow
	r.db.WithContext(ctx).
		Model(&entity.GuardadoReporte{}).
		Select("id_coleccion, COUNT(*) AS total").
		Where("id_coleccion IN ?", ids).
		Group("id_coleccion").
		Scan(&conteos)

	conteoMap := make(map[string]int64, len(conteos))
	for _, row := range conteos {
		conteoMap[row.IDColeccion] = row.Total
	}

	// Obtener la imagen principal del último reporte guardado en cada colección
	for i := range colecciones {
		colecciones[i].TotalReportes = conteoMap[colecciones[i].IDColeccion]
		var portada string
		r.db.WithContext(ctx).Raw(`
			SELECT im.url
			FROM guardado_reportes gr
			JOIN imagen_mascotas im ON im.id_reporte_mascota = gr.id_reporte_mascota
			WHERE gr.id_coleccion = ?
			ORDER BY gr.creado_en DESC, im.orden ASC
			LIMIT 1
		`, colecciones[i].IDColeccion).Scan(&portada)
		colecciones[i].PortadaURL = portada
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
	r.db.WithContext(ctx).Model(&entity.GuardadoReporte{}).
		Where("id_coleccion = ?", c.IDColeccion).
		Count(&total)
	c.TotalReportes = total

	var portada string
	r.db.WithContext(ctx).Raw(`
		SELECT im.url
		FROM guardado_reportes gr
		JOIN imagen_mascotas im ON im.id_reporte_mascota = gr.id_reporte_mascota
		WHERE gr.id_coleccion = ?
		ORDER BY gr.creado_en DESC, im.orden ASC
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

func (r *postgresGuardadoReporteRepository) ListByUsuario(ctx context.Context, idUsuario string, idColeccion *string, soloSinColeccion bool, page, limit int) ([]entity.GuardadoReporte, int64, error) {
	var guardados []entity.GuardadoReporte
	var total int64

	base := r.db.WithContext(ctx).
		Model(&entity.GuardadoReporte{}).
		Where("id_usuario = ?", idUsuario)

	if soloSinColeccion {
		base = base.Where("id_coleccion IS NULL")
	} else if idColeccion != nil && *idColeccion != "" {
		base = base.Where("id_coleccion = ?", *idColeccion)
	}

	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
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
		Order("creado_en DESC").
		Offset(offset).
		Limit(limit).
		Find(&guardados).Error
	if err != nil {
		return nil, 0, err
	}

	// Poblar conteos rápidos de likes y comentarios por reporte
	for i := range guardados {
		idRep := guardados[i].IDReporteMascota

		var totalLikes int64
		r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
			Where("id_reporte_mascota = ?", idRep).
			Count(&totalLikes)
		guardados[i].ReporteMascota.TotalLikes = int(totalLikes)

		var totalComentarios int64
		r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota = ? AND esta_eliminado = false", idRep).
			Count(&totalComentarios)
		guardados[i].ReporteMascota.TotalComentarios = int(totalComentarios)

		var liked int64
		r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
			Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idRep).
			Count(&liked)
		guardados[i].ReporteMascota.LikedPorUsuario = liked > 0
	}

	return guardados, total, nil
}

func (r *postgresGuardadoReporteRepository) CountByUsuario(ctx context.Context, idUsuario string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Model(&entity.GuardadoReporte{}).
		Where("id_usuario = ?", idUsuario).
		Count(&total).Error
	return total, err
}
