package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresAvistamientoRepository struct {
	db *gorm.DB
}

// NewPostgresAvistamientoRepository crea una nueva instancia del repositorio de avistamientos para Postgres.
func NewPostgresAvistamientoRepository(db *gorm.DB) repository.AvistamientoRepository {
	return &postgresAvistamientoRepository{db: db}
}

func (r *postgresAvistamientoRepository) Create(ctx context.Context, avistamiento *entity.Avistamiento) error {
	return r.db.WithContext(ctx).Create(avistamiento).Error
}

func (r *postgresAvistamientoRepository) GetByID(ctx context.Context, id string) (*entity.Avistamiento, error) {
	var avistamiento entity.Avistamiento
	err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("UsuarioInformante").
		First(&avistamiento, "id_avistamiento = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &avistamiento, nil
}

func (r *postgresAvistamientoRepository) GetByReporteID(ctx context.Context, reporteID string) ([]entity.Avistamiento, error) {
	var avistamientos []entity.Avistamiento
	err := r.db.WithContext(ctx).
		Preload("Imagenes").
		Preload("UsuarioInformante").
		Where("id_reporte_mascota = ?", reporteID).
		Order("creado_en DESC").
		Find(&avistamientos).Error
	return avistamientos, err
}

func (r *postgresAvistamientoRepository) UpdateEstado(ctx context.Context, id string, estado int) error {
	return r.db.WithContext(ctx).
		Model(&entity.Avistamiento{}).
		Where("id_avistamiento = ?", id).
		Update("estado", estado).Error
}

func (r *postgresAvistamientoRepository) CreateImagen(ctx context.Context, imagen *entity.ImagenAvistamiento) error {
	return r.db.WithContext(ctx).Create(imagen).Error
}

func (r *postgresAvistamientoRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Avistamiento{}, "id_avistamiento = ?", id).Error
}
