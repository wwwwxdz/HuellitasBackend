package persistence

import (
	"context"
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

	baseQuery := r.db.WithContext(ctx).Table("reporte_mascotas AS rm")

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
	if filtros.Tipo != "" {
		baseQuery = baseQuery.Where("rm.tipo = ?", filtros.Tipo)
	}
	if filtros.IDUsuario != "" {
		baseQuery = baseQuery.Where("rm.id_usuario = ?", filtros.IDUsuario)
	}
	if filtros.StartDate != "" {
		baseQuery = baseQuery.Where("rm.creado_en >= ?", filtros.StartDate)
	}
	if filtros.EndDate != "" {
		baseQuery = baseQuery.Where("rm.creado_en <= ?", filtros.EndDate+" 23:59:59")
	}

	// Filtro por radio geográfico (Haversine Formula)
	if filtros.Latitud != 0 && filtros.Longitud != 0 && filtros.Radio > 0 {
		println("INFO: Aplicando filtro de radio de", filtros.Radio, "km desde (", filtros.Latitud, ",", filtros.Longitud, ")")
		// 6371 es el radio de la tierra en km
		baseQuery = baseQuery.Where(`(6371 * acos(
			cos(radians(?)) * cos(radians(rm.latitud)) * 
			cos(radians(rm.longitud) - radians(?)) + 
			sin(radians(?)) * sin(radians(rm.latitud))
		)) <= ?`, filtros.Latitud, filtros.Longitud, filtros.Latitud, filtros.Radio)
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

	// Consulta principal con los IDs obtenidos
	selectQuery := `rm.*,
		(SELECT COUNT(*) FROM comentario_reportes c
		 WHERE c.id_reporte_mascota = rm.id_reporte_mascota
		 AND c.esta_eliminado = false) AS total_comentarios,
		(SELECT COUNT(*) FROM like_reportes l
		 WHERE l.id_reporte_mascota = rm.id_reporte_mascota) AS total_likes`

	if filtros.IDUsuarioActual != "" {
		selectQuery += `,
		EXISTS(SELECT 1 FROM like_reportes lu
		 WHERE lu.id_reporte_mascota = rm.id_reporte_mascota
		 AND lu.id_usuario = '` + filtros.IDUsuarioActual + `') AS liked_por_usuario`
	} else {
		selectQuery += `, false AS liked_por_usuario`
	}

	type ReporteConConteos struct {
		entity.ReporteMascota
		TotalComentarios int  `gorm:"column:total_comentarios"`
		TotalLikes       int  `gorm:"column:total_likes"`
		LikedPorUsuario  bool `gorm:"column:liked_por_usuario"`
	}

	var resultados []ReporteConConteos
	if err := r.db.WithContext(ctx).
		Table("reporte_mascotas AS rm").
		Select(selectQuery).
		Where("rm.id_reporte_mascota IN ?", ids).
		Order("rm.creado_en DESC").
		Find(&resultados).Error; err != nil {
		return nil, 0, err
	}

	// Guardar los conteos calculados en un mapa por ID
	conteosMap := make(map[string]ReporteConConteos, len(resultados))
	for _, res := range resultados {
		conteosMap[res.IDReporteMascota] = res
	}

	// Preload de Imagenes y Usuario
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Where("id_reporte_mascota IN ?", ids).
		Order("creado_en DESC").
		Find(&reportes).Error; err != nil {
		return nil, 0, err
	}

	// Re-aplicar los conteos calculados usando el mapa (por ID, no por índice)
	for i := range reportes {
		if conteo, ok := conteosMap[reportes[i].IDReporteMascota]; ok {
			reportes[i].TotalComentarios = conteo.TotalComentarios
			reportes[i].TotalLikes = conteo.TotalLikes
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
				"tipo":                        reporte.Tipo,
				"raza":                        reporte.Raza,
				"nombre":                      reporte.Nombre,
				"sexo":                        reporte.Sexo,
				"tamanio":                     reporte.Tamanio,
				"color":                       reporte.Color,
				"color_secundario":            reporte.ColorSecundario,
				"pelo":                        reporte.Pelo,
				"caracteristicas_especiales":  reporte.CaracteristicasEspeciales,
				"descripcion":                 reporte.Descripcion,
				"estado":                      reporte.Estado,
				"latitud":                     reporte.Latitud,
				"longitud":                    reporte.Longitud,
				"fecha_avistamiento":          reporte.FechaAvistamiento,
				"hora_avistamiento":           reporte.HoraAvistamiento,
				"esta_archivado":              reporte.EstaArchivado,
				"ubicacion":                   reporte.Ubicacion,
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
