package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresCompartirRepository struct {
	db *gorm.DB
}

func NewPostgresCompartirRepository(db *gorm.DB) repository.CompartirRepository {
	return &postgresCompartirRepository{db: db}
}

func (r *postgresCompartirRepository) Compartir(ctx context.Context, idUsuario, idReporte string) error {
	compartido := &entity.Compartir{
		IDUsuario:        idUsuario,
		IDReporteMascota: idReporte,
	}
	// Ignorar error si ya existe (para evitar duplicados por click doble)
	return r.db.WithContext(ctx).FirstOrCreate(compartido, entity.Compartir{
		IDUsuario:        idUsuario,
		IDReporteMascota: idReporte,
	}).Error
}

func (r *postgresCompartirRepository) Descompartir(ctx context.Context, idUsuario, idReporte string) error {
	return r.db.WithContext(ctx).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Delete(&entity.Compartir{}).Error
}

func (r *postgresCompartirRepository) EsCompartido(ctx context.Context, idUsuario, idReporte string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Compartir{}).
		Where("id_usuario = ? AND id_reporte_mascota = ?", idUsuario, idReporte).
		Count(&count).Error
	return count > 0, err
}

func (r *postgresCompartirRepository) ObtenerTotalCompartidos(ctx context.Context, idReporte string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Compartir{}).
		Where("id_reporte_mascota = ?", idReporte).
		Count(&count).Error
	return int(count), err
}

// CompartidosPorUsuario usa fn_obtener_compartidos_usuario + Preload batch para eliminar el N+1 (61 queries -> 2).
func (r *postgresCompartirRepository) CompartidosPorUsuario(ctx context.Context, idUsuario string) ([]entity.Compartir, error) {
	type sharedSPResult struct {
		IDUsuario        string    `gorm:"column:id_usuario"`
		IDReporteMascota string    `gorm:"column:id_reporte_mascota"`
		CreadoEn         time.Time `gorm:"column:creado_en"`
		CalcLikes        int       `gorm:"column:calc_likes"`
		CalcComentarios  int       `gorm:"column:calc_comentarios"`
		LikedPorUsuario  bool      `gorm:"column:liked_por_usuario"`
	}

	var rows []sharedSPResult
	if err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_compartidos_usuario(?)",
		idUsuario,
	).Scan(&rows).Error; err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return []entity.Compartir{}, nil
	}

	ids := make([]string, len(rows))
	for i := range rows {
		ids[i] = rows[i].IDReporteMascota
	}

	var reportes []entity.ReporteMascota
	if err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("Usuario").
		Where("id_reporte_mascota IN ?", ids).
		Find(&reportes).Error; err != nil {
		return nil, err
	}

	repMap := make(map[string]entity.ReporteMascota, len(reportes))
	for _, rep := range reportes {
		repMap[rep.IDReporteMascota] = rep
	}

	compartidos := make([]entity.Compartir, 0, len(rows))
	for _, row := range rows {
		rep, ok := repMap[row.IDReporteMascota]
		if !ok {
			continue
		}
		rep.TotalLikes = row.CalcLikes
		rep.TotalComentarios = row.CalcComentarios
		rep.LikedPorUsuario = row.LikedPorUsuario
		rep.EstaCompartido = true

		compartidos = append(compartidos, entity.Compartir{
			IDUsuario:        row.IDUsuario,
			IDReporteMascota: row.IDReporteMascota,
			CreadoEn:         row.CreadoEn,
			ReporteMascota:   rep,
		})
	}

	return compartidos, nil
}
