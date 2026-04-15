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

func (r *postgresReporteMascotaRepository) FindAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, error) {
	var reportes []entity.ReporteMascota

	query := r.db.WithContext(ctx).
		Table("reporte_mascotas AS rm").
		Select(`rm.*,
			(SELECT COUNT(*) FROM comentario_reportes c
			 WHERE c.id_reporte_mascota = rm.id_reporte_mascota
			 AND c.esta_eliminado = false) AS total_comentarios,
			(SELECT COUNT(*) FROM like_reportes l
			 WHERE l.id_reporte_mascota = rm.id_reporte_mascota) AS total_likes`).
		Preload("Imagenes").
		Preload("Usuario")

	if filtros.Search != "" {
		query = query.Where("rm.nombre ILIKE ?", "%"+filtros.Search+"%")
	}
	if filtros.Estado != 0 {
		query = query.Where("rm.estado = ?", filtros.Estado)
	}
	if filtros.Ubicacion != "" {
		query = query.Where("rm.ubicacion ILIKE ?", "%"+filtros.Ubicacion+"%")
	}
	if filtros.StartDate != "" {
		query = query.Where("rm.creado_en >= ?", filtros.StartDate)
	}
	if filtros.EndDate != "" {
		query = query.Where("rm.creado_en <= ?", filtros.EndDate+" 23:59:59")
	}

	if err := query.Order("rm.creado_en DESC").Find(&reportes).Error; err != nil {
		return nil, err
	}
	return reportes, nil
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
	return r.db.WithContext(ctx).Model(reporte).
		Where("id_reporte_mascota = ?", reporte.IDReporteMascota).
		Updates(map[string]interface{}{
			"id_usuario":                  reporte.IDUsuario,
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
		}).Error
}

func (r *postgresReporteMascotaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.ReporteMascota{}, "id_reporte_mascota = ?", id).Error
}
