package persistence

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type postgresReporteMascotaRepository struct {
	db *gorm.DB
}

func NewPostgresReporteMascotaRepository(db *gorm.DB) repository.ReporteMascotaRepository {
	return &postgresReporteMascotaRepository{db: db}
}

func (r *postgresReporteMascotaRepository) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	var imagenes []string
	for _, img := range reporte.Imagenes {
		imagenes = append(imagenes, img.URL)
	}

	lat, lng := 0.0, 0.0
	if reporte.Ubicacion != nil {
		lat = reporte.Ubicacion.Lat
		lng = reporte.Ubicacion.Lng
	}

	var idReporte string
	err := r.db.WithContext(ctx).Raw(
		"SELECT fn_crear_reporte(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		reporte.IDUsuario,
		validUUIDOrNil(reporte.IDEspecie),
		validUUIDOrNil(reporte.IDRaza),
		reporte.Nombre,
		reporte.Descripcion,
		reporte.Estado,
		lat,
		lng,
		reporte.Direccion,
		reporte.Radio,
		reporte.FechaAvistamiento,
		reporte.HoraAvistamiento,
		reporte.Departamento,
		reporte.Provincia,
		reporte.Distrito,
		reporte.Caracteristicas,
		pq.Array(imagenes),
		reporte.Collar,
		reporte.CollarColor,
		reporte.Recompensa,
		reporte.MontoRecompensa,
		validUUIDOrNil(reporte.IDReporteMascota),
	).Scan(&idReporte).Error

	if err == nil {
		reporte.IDReporteMascota = idReporte
		updates := map[string]interface{}{}
		if reporte.IDTamanio != nil && *reporte.IDTamanio != "" {
			updates["id_tamanio"] = *reporte.IDTamanio
		}
		if reporte.IDPelaje != nil && *reporte.IDPelaje != "" {
			updates["id_pelaje"] = *reporte.IDPelaje
		}
		if reporte.IDOrganizacion != nil && *reporte.IDOrganizacion != "" {
			updates["id_organizacion"] = *reporte.IDOrganizacion
		}
		if len(updates) > 0 {
			_ = r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).Where("id_reporte_mascota = ?", idReporte).Updates(updates).Error
		}
	}
	return err
}

func (r *postgresReporteMascotaRepository) FindAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error) {
	var reportes []entity.ReporteMascota
	var total int64

	// 1. Configuración de Paginación
	limit := filtros.Limit
	if limit <= 0 {
		limit = 12
	}
	page := filtros.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	// Ruta dedicada cuando se filtran reportes publicados por una organización aliada
	if filtros.IDOrganizacion != "" {
		q := r.db.WithContext(ctx).
			Model(&entity.ReporteMascota{}).
			Where("id_organizacion = ? AND eliminado = 0 AND esta_archivado = false", filtros.IDOrganizacion)
		if filtros.Estado > 0 {
			q = q.Where("estado = ?", filtros.Estado)
		}
		if err := q.Count(&total).Error; err != nil {
			return nil, 0, err
		}
		orderClause := "creado_en DESC"
		if filtros.OrderBy == "asc" {
			orderClause = "creado_en ASC"
		}
		if err := q.
			Preload("Imagenes").
			Preload("Usuario").
			Preload("Organizacion").
			Preload("Especie").
			Preload("Raza").
			Preload("Tamanio").
			Preload("Pelaje").
			Order(orderClause).
			Limit(limit).
			Offset(offset).
			Find(&reportes).Error; err != nil {
			return nil, 0, err
		}
		return reportes, total, nil
	}

	// 2. Ejecución del Stored Procedure
	type SPResult struct {
		IDReporteMascota    string    `gorm:"column:id_reporte_mascota"`
		DistanciaMetros     float64   `gorm:"column:distancia_metros"`
		CalcLikes           int       `gorm:"column:calc_likes"`
		CalcComentarios     int       `gorm:"column:calc_comentarios"`
		LikedPorUsuario     bool      `gorm:"column:liked_por_usuario"`
		CompartidoPorID     *string   `gorm:"column:compartido_por_id"`
		CompartidoPorNombre *string   `gorm:"column:compartido_por_nombre"`
		CreadoEnFeed        time.Time `gorm:"column:creado_en_feed"`
		TotalCount          int64     `gorm:"column:total_count"`
	}

	var spResultados []SPResult
	var err error

	if filtros.IDUsuarioLike != "" {
		err = r.db.WithContext(ctx).Raw(
			"SELECT * FROM fn_obtener_reportes_gustados(?, ?, ?, ?, ?, ?)",
			nilIfEmpty(filtros.IDUsuarioLike),
			nilIfEmpty(filtros.IDUsuarioActual),
			nilIfEmpty(filtros.StartDate),
			nilIfEmpty(filtros.EndDate),
			limit,
			offset,
		).Scan(&spResultados).Error
	} else {
		err = r.db.WithContext(ctx).Raw(
			"SELECT * FROM fn_obtener_feed_mascotas(?::uuid, ?::double precision, ?::double precision, ?::double precision, ?::text, ?::int, ?::uuid, ?::uuid, ?::uuid, ?::date, ?::date, ?::int, ?::int, ?::text, ?::text, ?::text, ?::text, ?::text)",
			nilIfEmpty(filtros.IDUsuarioActual),
			nilIfZero(filtros.Latitud),
			nilIfZero(filtros.Longitud),
			nilIfZero(filtros.Radio*1000), // Radio en metros
			nilIfEmpty(filtros.Search),
			nilIfZeroInt(filtros.Estado),
			validUUIDOrNil(filtros.IDEspecie),
			validUUIDOrNil(filtros.IDRaza),
			nilIfEmpty(filtros.IDUsuario), // Autor del reporte
			nilIfEmpty(filtros.StartDate),
			nilIfEmpty(filtros.EndDate),
			limit,
			offset,
			orderByOrDefault(filtros.OrderBy), // 'desc' = más recientes, 'asc' = más antiguos
			nilIfEmpty(filtros.Ubicacion),
			nilIfEmpty(filtros.Departamento),
			nilIfEmpty(filtros.Provincia),
			nilIfEmpty(filtros.Distrito),
		).Scan(&spResultados).Error
	}

	if err != nil {
		return nil, 0, fmt.Errorf("error al ejecutar SP: %w", err)
	}

	if len(spResultados) == 0 {
		return []entity.ReporteMascota{}, 0, nil
	}

	total = spResultados[0].TotalCount

	// 5. Preparar IDs únicos para precargar
	var ids []string
	idSet := make(map[string]bool)
	for _, res := range spResultados {
		if !idSet[res.IDReporteMascota] {
			idSet[res.IDReporteMascota] = true
			ids = append(ids, res.IDReporteMascota)
		}
	}

	// 6. Preload de objetos completos (usando los IDs del SP)
	var dbReportes []entity.ReporteMascota
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Preload("Organizacion").
		Preload("Especie").
		Preload("Raza").
		Preload("Tamanio").
		Preload("Pelaje").
		Where("id_reporte_mascota IN ?", ids).
		Find(&dbReportes).Error; err != nil {
		return nil, 0, err
	}

	// Crear mapa para acceso rápido
	reporteMap := make(map[string]entity.ReporteMascota)
	for _, rep := range dbReportes {
		reporteMap[rep.IDReporteMascota] = rep
	}

	// Consultar si están compartidos por el usuario actual y los totales
	estaCompartidoMap := make(map[string]bool)
	totalesCompartidosMap := make(map[string]int)

	if len(ids) > 0 {
		type CompartidoStats struct {
			IDReporteMascota string `gorm:"column:id_reporte_mascota"`
			Total            int64  `gorm:"column:total"`
			Mine             bool   `gorm:"column:mine"`
		}
		var stats []CompartidoStats
		if filtros.IDUsuarioActual != "" {
			r.db.WithContext(ctx).Raw(`
				SELECT
					id_reporte_mascota,
					COUNT(*) AS total,
					BOOL_OR(id_usuario = ?) AS mine
				FROM compartido_reportes
				WHERE id_reporte_mascota IN ?
				GROUP BY id_reporte_mascota
			`, filtros.IDUsuarioActual, ids).Scan(&stats)
		} else {
			r.db.WithContext(ctx).Raw(`
				SELECT
					id_reporte_mascota,
					COUNT(*) AS total,
					false AS mine
				FROM compartido_reportes
				WHERE id_reporte_mascota IN ?
				GROUP BY id_reporte_mascota
			`, ids).Scan(&stats)
		}

		for _, s := range stats {
			totalesCompartidosMap[s.IDReporteMascota] = int(s.Total)
			estaCompartidoMap[s.IDReporteMascota] = s.Mine
		}
	}

	// 7. Reconstruir lista en el orden exacto del SP
	reportes = make([]entity.ReporteMascota, 0, len(spResultados))
	for _, res := range spResultados {
		rep, ok := reporteMap[res.IDReporteMascota]
		if !ok {
			continue
		}
		// Clonar reporte para evitar mutación del mapa si aparece múltiples veces
		clon := rep
		clon.TotalLikes = res.CalcLikes
		clon.TotalComentarios = res.CalcComentarios
		clon.LikedPorUsuario = res.LikedPorUsuario
		clon.CompartidoPorID = res.CompartidoPorID
		clon.CompartidoPorNombre = res.CompartidoPorNombre
		clon.CreadoEnFeed = res.CreadoEnFeed
		clon.EstaCompartido = estaCompartidoMap[res.IDReporteMascota]
		clon.TotalCompartidos = totalesCompartidosMap[res.IDReporteMascota]

		reportes = append(reportes, clon)
	}

	// Si el usuario actúa como una organización aprobada, resolver LikedPorUsuario de esa organización en 1 batch O(1)
	if activeOrgID := entity.ActiveOrganizacionIDFromContext(ctx); activeOrgID != "" && len(reportes) > 0 {
		ids := make([]string, len(reportes))
		for i := range reportes {
			ids[i] = reportes[i].IDReporteMascota
		}
		var orgLikedIDs []string
		if err := r.db.WithContext(ctx).Raw(
			"SELECT id_reporte_mascota FROM like_reportes WHERE id_organizacion = ? AND id_reporte_mascota IN ?",
			activeOrgID,
			ids,
		).Scan(&orgLikedIDs).Error; err == nil {
			orgLikedSet := make(map[string]struct{}, len(orgLikedIDs))
			for _, id := range orgLikedIDs {
				orgLikedSet[id] = struct{}{}
			}
			for i := range reportes {
				_, reportes[i].LikedPorUsuario = orgLikedSet[reportes[i].IDReporteMascota]
			}
		}
	}

	return reportes, total, nil
}
func (r *postgresReporteMascotaRepository) GetStats(ctx context.Context) (*repository.ReportStats, error) {
	var stats repository.ReportStats
	err := r.db.WithContext(ctx).Table("reporte_mascotas").
		Where("eliminado = 0 AND esta_archivado = false").
		Select(`COUNT(*) as total, 
			COUNT(*) FILTER (WHERE estado = 1) as encontrados,
			COUNT(*) FILTER (WHERE estado = 2) as perdidos,
			COUNT(*) FILTER (WHERE estado = 3) as avistados,
			COUNT(*) FILTER (WHERE estado = 4) as reunidos,
			COUNT(*) FILTER (WHERE estado = 5) as adopciones`).
		Scan(&stats).Error
	return &stats, err
}

func (r *postgresReporteMascotaRepository) GetDashboardStats(ctx context.Context) (*repository.AdminDashboardStats, error) {
	var jsonStr string
	err := r.db.WithContext(ctx).Raw("SELECT fn_obtener_estadisticas_dashboard()").Scan(&jsonStr).Error
	if err != nil {
		return nil, err
	}

	var stats repository.AdminDashboardStats
	err = json.Unmarshal([]byte(jsonStr), &stats)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *postgresReporteMascotaRepository) FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	var reporte entity.ReporteMascota
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Preload("Organizacion").
		Preload("Especie").
		Preload("Raza").
		Preload("Tamanio").
		Preload("Pelaje").
		First(&reporte, "id_reporte_mascota = ?", id).Error; err != nil {
		return nil, err
	}
	return &reporte, nil
}

// FindBasicByID obtiene únicamente los datos mínimos de un reporte activo (sin preloads pesados).
func (r *postgresReporteMascotaRepository) FindBasicByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	var row struct {
		IDReporteMascota string `gorm:"column:id_reporte_mascota"`
		IDUsuario        string `gorm:"column:id_usuario"`
		EspecieNombre    string `gorm:"column:especie_nombre"`
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT rm.id_reporte_mascota, rm.id_usuario, COALESCE(e.nombre, '') AS especie_nombre
		FROM reporte_mascotas rm
		LEFT JOIN especies e ON e.id_especie = rm.id_especie
		WHERE rm.id_reporte_mascota = ? AND rm.eliminado = 0
		LIMIT 1
	`, id).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.IDReporteMascota == "" {
		return nil, gorm.ErrRecordNotFound
	}
	return &entity.ReporteMascota{
		IDReporteMascota: row.IDReporteMascota,
		IDUsuario:        row.IDUsuario,
		Especie:          entity.Especie{Nombre: row.EspecieNombre},
	}, nil
}

// FindPendientesRecordatorio devuelve reportes activos (perdido/encontrado/avistado) que llevan >=15 o >=30 días sin actualización.
func (r *postgresReporteMascotaRepository) FindPendientesRecordatorio(ctx context.Context, limit int) ([]repository.ReporteRecordatorioCandidato, error) {
	if limit <= 0 {
		limit = 50
	}
	var candidatos []repository.ReporteRecordatorioCandidato
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			rm.id_reporte_mascota,
			rm.id_usuario,
			COALESCE(u.nombre, '') AS usuario_nombre,
			COALESCE(u.email, '') AS usuario_email,
			COALESCE(rm.nombre, '') AS nombre_mascota,
			rm.estado,
			COALESCE(rm.recordatorio_nivel, 0) AS recordatorio_nivel,
			COALESCE(rm.actualizado_en, rm.creado_en) AS fecha_referencia
		FROM reporte_mascotas rm
		JOIN usuarios u ON u.id_usuario = rm.id_usuario
		WHERE rm.eliminado = 0
		  AND rm.esta_archivado = false
		  AND rm.estado IN (1, 2, 3)
		  AND COALESCE(u.esta_baneado, false) = false
		  AND (
			(COALESCE(rm.recordatorio_nivel, 0) = 0 AND COALESCE(rm.actualizado_en, rm.creado_en) <= NOW() - INTERVAL '15 days')
			OR
			(COALESCE(rm.recordatorio_nivel, 0) < 2 AND COALESCE(rm.actualizado_en, rm.creado_en) <= NOW() - INTERVAL '30 days')
		  )
		ORDER BY COALESCE(rm.actualizado_en, rm.creado_en) ASC
		LIMIT ?
	`, limit).Scan(&candidatos).Error
	if err != nil {
		return nil, err
	}
	return candidatos, nil
}

// MarcarRecordatorioEnviado avanza atómicamente recordatorio_nivel (idempotente entre réplicas).
func (r *postgresReporteMascotaRepository) MarcarRecordatorioEnviado(ctx context.Context, idReporte string, nuevoNivel int) (bool, error) {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE reporte_mascotas
		SET recordatorio_nivel = ?, ultimo_recordatorio_en = NOW()
		WHERE id_reporte_mascota = ?
		  AND COALESCE(recordatorio_nivel, 0) < ?
	`, nuevoNivel, idReporte, nuevoNivel)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// MarcarReunido cierra un reporte activo marcándolo como estado=4 (reunido) junto a su historia y evidencia opcional.
func (r *postgresReporteMascotaRepository) MarcarReunido(ctx context.Context, idReporte string, datos repository.ReencuentroDatos) error {
	now := time.Now()
	// Conserva el estado original (ej. Perdido=2 / Encontrado=1) y marca el reencuentro vía reunido_en
	updates := map[string]interface{}{
		"historia_reencuentro":  datos.HistoriaReencuentro,
		"foto_reencuentro":      datos.FotoReencuentro,
		"reunido_en":            now,
		"reunido_con_ayuda_app": datos.ReunidoConAyudaApp,
		"id_usuario_ayudante":   datos.IDUsuarioAyudante,
		"id_avistamiento_clave": datos.IDAvistamientoClave,
		"actualizado_en":        now,
	}
	return r.db.WithContext(ctx).
		Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ? AND eliminado = 0", idReporte).
		Updates(updates).Error
}

func (r *postgresReporteMascotaRepository) Update(ctx context.Context, reporte *entity.ReporteMascota) error {
	var imagenes []string
	for _, img := range reporte.Imagenes {
		imagenes = append(imagenes, img.URL)
	}

	lat, lng := 0.0, 0.0
	if reporte.Ubicacion != nil {
		lat = reporte.Ubicacion.Lat
		lng = reporte.Ubicacion.Lng
	}

	err := r.db.WithContext(ctx).Exec(
		"SELECT fn_actualizar_reporte(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		reporte.IDReporteMascota,
		validUUIDOrNil(reporte.IDEspecie),
		validUUIDOrNil(reporte.IDRaza),
		reporte.Nombre,
		reporte.Descripcion,
		reporte.Estado,
		lat,
		lng,
		reporte.Direccion,
		reporte.Radio,
		reporte.FechaAvistamiento,
		reporte.HoraAvistamiento,
		reporte.Departamento,
		reporte.Provincia,
		reporte.Distrito,
		reporte.Caracteristicas,
		pq.Array(imagenes),
		reporte.EstaArchivado,
		reporte.Collar,
		reporte.CollarColor,
		reporte.Recompensa,
		reporte.MontoRecompensa,
	).Error

	if err == nil {
		updates := map[string]interface{}{}
		if reporte.IDTamanio != nil && *reporte.IDTamanio != "" {
			updates["id_tamanio"] = *reporte.IDTamanio
		}
		if reporte.IDPelaje != nil && *reporte.IDPelaje != "" {
			updates["id_pelaje"] = *reporte.IDPelaje
		}
		if reporte.IDOrganizacion != nil && *reporte.IDOrganizacion != "" {
			updates["id_organizacion"] = *reporte.IDOrganizacion
		}
		if len(updates) > 0 {
			_ = r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).Where("id_reporte_mascota = ?", reporte.IDReporteMascota).Updates(updates).Error
		}
	}

	return err
}

func (r *postgresReporteMascotaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota = ?", id).
		Updates(map[string]interface{}{"eliminado": 1, "esta_archivado": true}).Error
}

func (r *postgresReporteMascotaRepository) DeleteBulk(ctx context.Context, ids []string) error {
	return r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).
		Where("id_reporte_mascota IN ?", ids).
		Updates(map[string]interface{}{"eliminado": 1, "esta_archivado": true}).Error
}

func (r *postgresReporteMascotaRepository) HardDelete(ctx context.Context, id string) error {
	return r.HardDeleteBulk(ctx, []string{id})
}

func (r *postgresReporteMascotaRepository) GetImageURLsByReportIDs(ctx context.Context, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var urls []string
	err := r.db.WithContext(ctx).Raw(`
		SELECT url FROM imagen_mascota WHERE id_reporte_mascota IN ? AND url <> ''
		UNION ALL
		SELECT ia.url
		FROM imagen_avistamientos ia
		JOIN avistamientos a ON a.id_avistamiento = ia.id_avistamiento
		WHERE a.id_reporte_mascota IN ? AND ia.url <> ''
		UNION ALL
		SELECT ic.url
		FROM imagen_comentarios ic
		JOIN comentario_reportes c ON c.id_comentario = ic.id_comentario
		WHERE c.id_reporte_mascota IN ? AND ic.url <> ''
	`, ids, ids, ids).Scan(&urls).Error
	if err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *postgresReporteMascotaRepository) HardDeleteBulk(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Limpiar avistamientos y sus imágenes
		var avistamientoIDs []string
		if err := tx.Model(&entity.Avistamiento{}).
			Where("id_reporte_mascota IN ?", ids).
			Pluck("id_avistamiento", &avistamientoIDs).Error; err != nil {
			return err
		}
		if len(avistamientoIDs) > 0 {
			if err := tx.Where("id_avistamiento IN ?", avistamientoIDs).Delete(&entity.ImagenAvistamiento{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id_avistamiento IN ?", avistamientoIDs).Delete(&entity.Avistamiento{}).Error; err != nil {
				return err
			}
		}

		// 2. Limpiar comentarios, sus likes y sus imágenes
		var comentarioIDs []string
		if err := tx.Model(&entity.ComentarioReporte{}).
			Where("id_reporte_mascota IN ?", ids).
			Pluck("id_comentario", &comentarioIDs).Error; err != nil {
			return err
		}
		if len(comentarioIDs) > 0 {
			if err := tx.Where("id_comentario IN ?", comentarioIDs).Delete(&entity.LikeComentario{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id_comentario IN ?", comentarioIDs).Delete(&entity.ImagenComentario{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id_comentario IN ?", comentarioIDs).Delete(&entity.ComentarioReporte{}).Error; err != nil {
				return err
			}
		}

		// 3. Limpiar relaciones directas del reporte
		if err := tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.ImagenMascota{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.HistorialReporteMascota{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.LikeReporte{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.GuardadoReporte{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.Compartir{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id_reporte_mascota_coincidente IN ?", ids).Delete(&entity.CoincidenciaComparacion{}).Error; err != nil {
			return err
		}

		// 4. Desvincular mensajes de chat (sin eliminar las conversaciones)
		if err := tx.Model(&entity.Mensaje{}).
			Where("id_reporte_mascota IN ?", ids).
			Update("id_reporte_mascota", nil).Error; err != nil {
			return err
		}

		// 5. Eliminar el/los reporte(s) definitivamente
		return tx.Where("id_reporte_mascota IN ?", ids).Delete(&entity.ReporteMascota{}).Error
	})
}

func (r *postgresReporteMascotaRepository) IncrementarComentarios(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE reporte_mascotas
		SET total_comentarios = (
			SELECT COUNT(*) FROM comentario_reportes WHERE id_reporte_mascota = ? AND esta_eliminado = false
		)
		WHERE id_reporte_mascota = ?
	`, id, id).Error
}

func (r *postgresReporteMascotaRepository) DecrementarComentarios(ctx context.Context, id string) error {
	return r.IncrementarComentarios(ctx, id)
}

func (r *postgresReporteMascotaRepository) IncrementarLikes(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE reporte_mascotas
		SET total_likes = (
			SELECT COUNT(*) FROM like_reportes WHERE id_reporte_mascota = ?
		)
		WHERE id_reporte_mascota = ?
	`, id, id).Error
}

func (r *postgresReporteMascotaRepository) DecrementarLikes(ctx context.Context, id string) error {
	return r.IncrementarLikes(ctx, id)
}

func (r *postgresReporteMascotaRepository) GetMapPoints(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, error) {
	type mapSPResult struct {
		IDReporteMascota string  `gorm:"column:id_reporte_mascota"`
		Nombre           string  `gorm:"column:nombre"`
		Estado           int     `gorm:"column:estado"`
		Latitud          float64 `gorm:"column:latitud"`
		Longitud         float64 `gorm:"column:longitud"`
		IDEspecie        string  `gorm:"column:id_especie"`
		FotoPrincipal    string  `gorm:"column:foto_principal"`
	}

	// Si no hay radio o centro, usamos un área por defecto (e.g., 50km)
	if filtros.Radio == 0 {
		filtros.Radio = 50
	}

	// Cálculo de Bounding Box para la búsqueda espacial
	latDelta := filtros.Radio / 111.0
	lngDelta := filtros.Radio / (111.0 * math.Cos(filtros.Latitud*math.Pi/180.0))

	if math.IsNaN(lngDelta) || math.IsInf(lngDelta, 0) {
		lngDelta = latDelta
	}

	var results []mapSPResult
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_puntos_mapa(?, ?, ?, ?, ?, ?, ?, ?)",
		filtros.Latitud-latDelta,
		filtros.Latitud+latDelta,
		filtros.Longitud-lngDelta,
		filtros.Longitud+lngDelta,
		nilIfZeroInt(filtros.Estado),
		validUUIDOrNil(filtros.IDEspecie),
		nilIfEmpty(filtros.StartDate),
		nilIfEmpty(filtros.EndDate),
	).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	hasCenter := filtros.Latitud != 0 || filtros.Longitud != 0
	reportes := make([]entity.ReporteMascota, 0, len(results))
	for _, res := range results {
		// El SP filtra por Bounding Box cuadrado (esquinas a √2 * R ≈ 1.414R);
		// aplicamos Haversine exacto para devolver únicamente puntos dentro del círculo real.
		if hasCenter && haversineKm(filtros.Latitud, filtros.Longitud, res.Latitud, res.Longitud) > filtros.Radio {
			continue
		}
		reportes = append(reportes, entity.ReporteMascota{
			IDReporteMascota: res.IDReporteMascota,
			Nombre:           res.Nombre,
			Estado:           res.Estado,
			IDEspecie:        res.IDEspecie,
			Ubicacion: &entity.Point{
				Lat: res.Latitud,
				Lng: res.Longitud,
			},
			Imagenes: []entity.ImagenMascota{
				{URL: res.FotoPrincipal},
			},
		})
	}

	return reportes, nil
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return earthRadiusKm * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func (r *postgresReporteMascotaRepository) GetRanking(ctx context.Context, metrica string, periodo string, limit int) ([]repository.RankingReporteItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	if metrica == "" {
		metrica = "vistas"
	}
	if periodo == "" {
		periodo = "7d"
	}

	var ranking []repository.RankingReporteItem
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_ranking_reportes(?, ?, ?)",
		metrica,
		periodo,
		limit,
	).Scan(&ranking).Error

	if err != nil {
		return nil, err
	}
	return ranking, nil
}

func (r *postgresReporteMascotaRepository) RegistrarVista(ctx context.Context, id string) (int64, error) {
	var totalVistas int64
	err := r.db.WithContext(ctx).Raw(
		"SELECT fn_registrar_vista_reporte(?::uuid)",
		id,
	).Scan(&totalVistas).Error

	if err != nil {
		return 0, err
	}
	return totalVistas, nil
}
