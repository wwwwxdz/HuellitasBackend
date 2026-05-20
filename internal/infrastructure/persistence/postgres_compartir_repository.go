package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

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
