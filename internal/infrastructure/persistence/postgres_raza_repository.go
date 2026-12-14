package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresRazaRepository struct {
	db *gorm.DB
}

func NewPostgresRazaRepository(db *gorm.DB) repository.RazaRepository {
	return &postgresRazaRepository{db}
}

func (r *postgresRazaRepository) Create(ctx context.Context, raza *entity.Raza) error {
	return r.db.WithContext(ctx).Create(raza).Error
}

func (r *postgresRazaRepository) GetAll(ctx context.Context) ([]entity.Raza, error) {
	var razas []entity.Raza
	err := r.db.WithContext(ctx).Preload("Especie").Order("nombre ASC").Find(&razas).Error
	return razas, err
}

func (r *postgresRazaRepository) GetByEspecie(ctx context.Context, idEspecie string) ([]entity.Raza, error) {
	var razas []entity.Raza
	err := r.db.WithContext(ctx).Where("id_especie = ?", idEspecie).Order("nombre ASC").Find(&razas).Error
	return razas, err
}

func (r *postgresRazaRepository) GetByID(ctx context.Context, id string) (*entity.Raza, error) {
	var raza entity.Raza
	err := r.db.WithContext(ctx).Preload("Especie").First(&raza, "id_raza = ?", id).Error
	return &raza, err
}

func (r *postgresRazaRepository) Update(ctx context.Context, raza *entity.Raza) error {
	return r.db.WithContext(ctx).Save(raza).Error
}

func (r *postgresRazaRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Raza{}, "id_raza = ?", id).Error
}
