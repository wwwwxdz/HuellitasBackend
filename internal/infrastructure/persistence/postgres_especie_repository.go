package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresEspecieRepository struct {
	db *gorm.DB
}

func NewPostgresEspecieRepository(db *gorm.DB) repository.EspecieRepository {
	return &postgresEspecieRepository{db}
}

func (r *postgresEspecieRepository) Create(ctx context.Context, especie *entity.Especie) error {
	return r.db.WithContext(ctx).Create(especie).Error
}

func (r *postgresEspecieRepository) GetAll(ctx context.Context) ([]entity.Especie, error) {
	var especies []entity.Especie
	err := r.db.WithContext(ctx).Order("CASE WHEN LOWER(nombre) = 'otros' THEN 1 ELSE 0 END, nombre ASC").Find(&especies).Error
	return especies, err
}

func (r *postgresEspecieRepository) GetByID(ctx context.Context, id string) (*entity.Especie, error) {
	var especie entity.Especie
	err := r.db.WithContext(ctx).First(&especie, "id_especie = ?", id).Error
	return &especie, err
}

func (r *postgresEspecieRepository) Update(ctx context.Context, especie *entity.Especie) error {
	return r.db.WithContext(ctx).Save(especie).Error
}

func (r *postgresEspecieRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Especie{}, "id_especie = ?", id).Error
}
