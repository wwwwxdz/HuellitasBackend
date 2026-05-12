package persistence

import (
	"context"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresReporteMascotaRepository struct {
	db *gorm.DB
}

func NewPostgresReporteMascotaRepository(db *gorm.DB) repository.ReporteMascotaRepository {
	return &postgresReporteMascotaRepository{db: db}
}

	func (r *postgresReporteMascotaRepository) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	return r.db.WithContext(ctx).Create(reporte).Error
}

func (r *postgresReporteMascotaRepository) FindAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error) {
	var reportes []entity.ReporteMascota

	// Paginación
	limit := filtros.Limit
	if limit <= 0 { limit = 12 }
	page := filtros.Page
	if page <= 0 { page = 1 }
	offset := (page - 1) * limit

	baseQuery := r.db.WithContext(ctx).Table("reporte_mascotas AS rm").Where("rm.esta_archivado = false")

	if filtros.Search != "" {
		baseQuery = baseQuery.Where("rm.nombre ILIKE ?", "%"+filtros.Search+"%")
	}
	if filtros.Estado != 0 {
		baseQuery = baseQuery.Where("rm.estado = ?", filtros.Estado)
	}
	if filtros.Ubicacion != "" {
		baseQuery = baseQuery.Where("rm.ubicacion ILIKE ?", "%"+filtros.Ubicacion+"%")
	}
	if filtros.Departamento != "" {
		baseQuery = baseQuery.Where("rm.departamento ILIKE ?", "%"+filtros.Departamento+"%")
	}
	if filtros.Provincia != "" {
		baseQuery = baseQuery.Where("rm.provincia ILIKE ?", "%"+filtros.Provincia+"%")
	}
	if filtros.Distrito != "" {
		baseQuery = baseQuery.Where("rm.distrito ILIKE ?", "%"+filtros.Distrito+"%")
	}
	if filtros.IDEspecie != "" {
		baseQuery = baseQuery.Where("rm.id_especie = ?", filtros.IDEspecie)
	}
	if filtros.IDRaza != "" {
		baseQuery = baseQuery.Where("rm.id_raza = ?", filtros.IDRaza)
	}
	if filtros.IDUsuario != "" {
		baseQuery = baseQuery.Where("rm.id_usuario = ?::uuid", filtros.IDUsuario)
	}
	if filtros.IDUsuarioLike != "" {
		baseQuery = baseQuery.Joins("INNER JOIN like_reportes lk ON lk.id_reporte_mascota = rm.id_reporte_mascota").
			Where("lk.id_usuario = ?::uuid", filtros.IDUsuarioLike)
	}
	if filtros.StartDate != "" {
		baseQuery = baseQuery.Where("rm.creado_en >= ?", filtros.StartDate)
	}
	if filtros.EndDate != "" {
		baseQuery = baseQuery.Where("rm.creado_en <= ?", filtros.EndDate+" 23:59:59")
	}

	// Filtro por radio geográfico con PostGIS
	if filtros.Latitud != 0 && filtros.Longitud != 0 && filtros.Radio > 0 {
		println("INFO: Aplicando filtro de radio de", filtros.Radio, "km desde (", filtros.Latitud, ",", filtros.Longitud, ")")
		// ST_DWithin usa metros para geography
		baseQuery = baseQuery.Where("ST_DWithin(rm.ubicacion, ST_GeogFromText(?), ?)", 
			fmt.Sprintf("POINT(%.15f %.15f)", filtros.Longitud, filtros.Latitud), 
			filtros.Radio * 1000)
	}

	// Contar total
	var total int64
	baseQuery.Count(&total)

	// Traer los IDs de los reportes primero para el preload eficiente
	var ids []string
	if err := baseQuery.
		Select("rm.id_reporte_mascota").
		Order("rm.creado_en DESC").
		Limit(limit).
		Offset(offset).
		Pluck("rm.id_reporte_mascota", &ids).Error; err != nil {
		return nil, 0, err
	}

	if len(ids) == 0 {
		return []entity.ReporteMascota{}, total, nil
	}

	// Consulta principal calculando totales en tiempo real para evitar desincronización
	selectQuery := `rm.id_reporte_mascota, 
		(SELECT COUNT(*) FROM like_reportes lr WHERE lr.id_reporte_mascota = rm.id_reporte_mascota) as calc_likes,
		(SELECT COUNT(*) FROM comentario_reportes cr WHERE cr.id_reporte_mascota = rm.id_reporte_mascota AND cr.esta_eliminado = false) as calc_comentarios`

	// Si filtramos por usuario que dio like, el INNER JOIN ya garantiza que liked_por_usuario=true para todos
	if filtros.IDUsuarioLike != "" {
		selectQuery += `, true AS liked_por_usuario`
	} else if filtros.IDUsuarioActual != "" {
		selectQuery += `,
		EXISTS(SELECT 1 FROM like_reportes lu
		 WHERE lu.id_usuario = ?::uuid
		 AND lu.id_reporte_mascota = rm.id_reporte_mascota) AS liked_por_usuario`
	} else {
		selectQuery += `, false AS liked_por_usuario`
	}

	type ReporteConConteos struct {
		IDReporteMascota string `gorm:"column:id_reporte_mascota"`
		CalcLikes        int    `gorm:"column:calc_likes"`
		CalcComentarios  int    `gorm:"column:calc_comentarios"`
		LikedPorUsuario  bool   `gorm:"column:liked_por_usuario"`
	}

	var resultados []ReporteConConteos
	q := r.db.WithContext(ctx).Table("reporte_mascotas AS rm")

	// Solo pasar IDUsuarioActual como param cuando hay subconsulta EXISTS (no aplica cuando IDUsuarioLike filtra)
	if filtros.IDUsuarioLike == "" && filtros.IDUsuarioActual != "" {
		q = q.Select(selectQuery, filtros.IDUsuarioActual)
	} else {
		q = q.Select(selectQuery)
	}

	if err := q.Where("rm.id_reporte_mascota IN (SELECT unnest(?::uuid[]))", ids).
		Find(&resultados).Error; err != nil {
		return nil, 0, err
	}

	// Guardar los conteos calculados en un mapa por ID
	conteosMap := make(map[string]ReporteConConteos, len(resultados))
	for _, res := range resultados {
		conteosMap[res.IDReporteMascota] = res
	}

	// Preload de Imagenes, Usuario, Especie y Raza
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Preload("Especie").
		Preload("Raza").
		Where("id_reporte_mascota IN (SELECT unnest(?::uuid[]))", ids).
		Order("creado_en DESC").
		Find(&reportes).Error; err != nil {
		return nil, 0, err
	}

	// Re-aplicar los conteos calculados usando el mapa (por ID, no por índice)
	for i := range reportes {
		if conteo, ok := conteosMap[reportes[i].IDReporteMascota]; ok {
			reportes[i].TotalComentarios = conteo.CalcComentarios
			reportes[i].TotalLikes = conteo.CalcLikes
			reportes[i].LikedPorUsuario = conteo.LikedPorUsuario
		}
	}

	return reportes, total, nil
}
func (r *postgresReporteMascotaRepository) GetStats(ctx context.Context) (*repository.ReportStats, error) {
	var stats repository.ReportStats
	err := r.db.WithContext(ctx).Table("reporte_mascotas").
		Select(`COUNT(*) as total, 
			COUNT(*) FILTER (WHERE estado = 1) as encontrados,
			COUNT(*) FILTER (WHERE estado = 2) as perdidos,
			COUNT(*) FILTER (WHERE estado = 3) as avistados,
			COUNT(*) FILTER (WHERE estado = 4) as reunidos`).
		Scan(&stats).Error
	return &stats, err
}

func (r *postgresReporteMascotaRepository) FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	var reporte entity.ReporteMascota
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Preload("Especie").
		Preload("Raza").
		Preload("Chat").
		Preload("Chat.UsuarioUno").
		Preload("Chat.UsuarioDos").
		Preload("Chat.Mensajes").
		First(&reporte, "id_reporte_mascota = ?", id).Error; err != nil {
		return nil, err
	}
	return &reporte, nil
}

func (r *postgresReporteMascotaRepository) Update(ctx context.Context, reporte *entity.ReporteMascota) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Actualizar campos básicos del reporte
		if err := tx.Model(reporte).
			Where("id_reporte_mascota = ?", reporte.IDReporteMascota).
			Updates(map[string]interface{}{
				"id_usuario":                 reporte.IDUsuario,
				"id_especie":                 reporte.IDEspecie,
				"id_raza":                    reporte.IDRaza,
				"nombre":                      reporte.Nombre,
				"caracteristicas":             reporte.Caracteristicas,
				"descripcion":                 reporte.Descripcion,
				"estado":                      reporte.Estado,
				"fecha_avistamiento":          reporte.FechaAvistamiento,
				"hora_avistamiento":           reporte.HoraAvistamiento,
				"esta_archivado":              reporte.EstaArchivado,
				"ubicacion":                   reporte.Ubicacion,
				"direccion":                   reporte.Direccion,
				"departamento":                reporte.Departamento,
				"provincia":                   reporte.Provincia,
				"distrito":                    reporte.Distrito,
				"radio":                       reporte.Radio,
			}).Error; err != nil {
			return err
		}

		// 2. Si se enviaron imágenes nuevas, sincronizarlas
		if len(reporte.Imagenes) > 0 {
			// Borrar imágenes anteriores
			if err := tx.Where("id_reporte_mascota = ?", reporte.IDReporteMascota).Delete(&entity.ImagenMascota{}).Error; err != nil {
				return err
			}

			// Insertar nuevas imágenes
			if err := tx.Create(&reporte.Imagenes).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *postgresReporteMascotaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.ReporteMascota{}, "id_reporte_mascota = ?", id).Error
}

func (r *postgresReporteMascotaRepository) IncrementarComentarios(ctx context.Context, id string) error {
	var actualTotal int64
	if err := r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_reporte_mascota = ? AND esta_eliminado = false", id).
		Count(&actualTotal).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ?", id).
		Update("total_comentarios", actualTotal).Error
}

func (r *postgresReporteMascotaRepository) DecrementarComentarios(ctx context.Context, id string) error {
	var actualTotal int64
	if err := r.db.WithContext(ctx).Model(&entity.ComentarioReporte{}).
		Where("id_reporte_mascota = ? AND esta_eliminado = false", id).
		Count(&actualTotal).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ?", id).
		Update("total_comentarios", actualTotal).Error
}

func (r *postgresReporteMascotaRepository) IncrementarLikes(ctx context.Context, id string) error {
	var actualTotal int64
	if err := r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
		Where("id_reporte_mascota = ?", id).
		Count(&actualTotal).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ?", id).
		Update("total_likes", actualTotal).Error
}

func (r *postgresReporteMascotaRepository) DecrementarLikes(ctx context.Context, id string) error {
	var actualTotal int64
	if err := r.db.WithContext(ctx).Model(&entity.LikeReporte{}).
		Where("id_reporte_mascota = ?", id).
		Count(&actualTotal).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ?", id).
		Update("total_likes", actualTotal).Error
}
