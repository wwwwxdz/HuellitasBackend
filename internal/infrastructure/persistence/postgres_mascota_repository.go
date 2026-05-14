package persistence

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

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
		"SELECT fn_crear_reporte(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		reporte.IDUsuario,
		nilIfEmpty(reporte.IDEspecie),
		nilIfEmpty(reporte.IDRaza),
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
	).Scan(&idReporte).Error

	if err == nil {
		reporte.IDReporteMascota = idReporte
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

	// 2. Ejecución del Stored Procedure
	type SPResult struct {
		IDReporteMascota string  `gorm:"column:id_reporte_mascota"`
		DistanciaMetros  float64 `gorm:"column:distancia_metros"`
		CalcLikes        int     `gorm:"column:calc_likes"`
		CalcComentarios  int     `gorm:"column:calc_comentarios"`
		LikedPorUsuario  bool    `gorm:"column:liked_por_usuario"`
		TotalCount       int64   `gorm:"column:total_count"`
	}

	var spResultados []SPResult
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_feed_mascotas(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		nilIfEmpty(filtros.IDUsuarioActual),
		nilIfZero(filtros.Latitud),
		nilIfZero(filtros.Longitud),
		nilIfZero(filtros.Radio*1000), // Radio en metros
		nilIfEmpty(filtros.Search),
		nilIfZeroInt(filtros.Estado),
		nilIfEmpty(filtros.IDEspecie),
		nilIfEmpty(filtros.IDRaza),
		nilIfEmpty(filtros.IDUsuario), // Autor del reporte
		limit,
		offset,
	).Scan(&spResultados).Error

	if err != nil {
		return nil, 0, fmt.Errorf("error al ejecutar SP: %w", err)
	}

	if len(spResultados) == 0 {
		return []entity.ReporteMascota{}, 0, nil
	}

	total = spResultados[0].TotalCount

	// 5. Preparar IDs y mapeo de metadatos
	var ids []string
	metadataMap := make(map[string]SPResult)
	for _, res := range spResultados {
		ids = append(ids, res.IDReporteMascota)
		metadataMap[res.IDReporteMascota] = res
	}

	// 6. Preload de objetos completos (usando los IDs del SP)
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Preload("Especie").
		Preload("Raza").
		Where("id_reporte_mascota IN ?", ids).
		Order("creado_en DESC").
		Find(&reportes).Error; err != nil {
		return nil, 0, err
	}

	// 7. Sincronizar conteos y estados calculados por el SP
	for i := range reportes {
		if meta, ok := metadataMap[reportes[i].IDReporteMascota]; ok {
			reportes[i].TotalLikes = meta.CalcLikes
			reportes[i].TotalComentarios = meta.CalcComentarios
			reportes[i].LikedPorUsuario = meta.LikedPorUsuario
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

func (r *postgresReporteMascotaRepository) GetDashboardStats(ctx context.Context) (*repository.AdminDashboardStats, error) {
	var result struct {
		TotalUsuarios      int64  `gorm:"column:total_usuarios"`
		UsuariosActivos24h int64  `gorm:"column:usuarios_activos_24h"`
		TotalReportes      int64  `gorm:"column:total_reportes"`
		ReportesHoy        int64  `gorm:"column:reportes_hoy"`
		MascotasReunidas   int64  `gorm:"column:mascotas_reunidas"`
		EspeciesPopulares  []byte `gorm:"column:especies_populares"`
		ReportesPorEstado  []byte `gorm:"column:reportes_por_estado"`
	}

	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_resumen_dashboard()").Scan(&result).Error
	if err != nil {
		return nil, err
	}

	stats := &repository.AdminDashboardStats{
		TotalUsuarios:      result.TotalUsuarios,
		UsuariosActivos24h: result.UsuariosActivos24h,
		TotalReportes:      result.TotalReportes,
		ReportesHoy:        result.ReportesHoy,
		MascotasReunidas:   result.MascotasReunidas,
	}

	// Decodificar JSONB
	if len(result.EspeciesPopulares) > 0 {
		_ = json.Unmarshal(result.EspeciesPopulares, &stats.EspeciesPopulares)
	}
	if len(result.ReportesPorEstado) > 0 {
		_ = json.Unmarshal(result.ReportesPorEstado, &stats.ReportesPorEstado)
	}

	return stats, nil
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
	var imagenes []string
	for _, img := range reporte.Imagenes {
		imagenes = append(imagenes, img.URL)
	}

	lat, lng := 0.0, 0.0
	if reporte.Ubicacion != nil {
		lat = reporte.Ubicacion.Lat
		lng = reporte.Ubicacion.Lng
	}

	return r.db.WithContext(ctx).Exec(
		"SELECT fn_actualizar_reporte(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		reporte.IDReporteMascota,
		nilIfEmpty(reporte.IDEspecie),
		nilIfEmpty(reporte.IDRaza),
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
	).Error
}

func (r *postgresReporteMascotaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Exec("SELECT fn_eliminar_reporte(?)", id).Error
}

func (r *postgresReporteMascotaRepository) DeleteBulk(ctx context.Context, ids []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			if err := tx.Exec("SELECT fn_eliminar_reporte(?)", id).Error; err != nil {
				return err
			}
		}
		return nil
	})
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
		"SELECT * FROM fn_obtener_puntos_mapa(?, ?, ?, ?, ?, ?)",
		filtros.Latitud-latDelta,
		filtros.Latitud+latDelta,
		filtros.Longitud-lngDelta,
		filtros.Longitud+lngDelta,
		nilIfZeroInt(filtros.Estado),
		nilIfEmpty(filtros.IDEspecie),
	).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	reportes := make([]entity.ReporteMascota, len(results))
	for i, res := range results {
		reportes[i] = entity.ReporteMascota{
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
		}
	}

	return reportes, nil
}
