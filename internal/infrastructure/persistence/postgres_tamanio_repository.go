package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresTamanioRepository struct {
	db *gorm.DB
}

func NewPostgresTamanioRepository(db *gorm.DB) repository.TamanioRepository {
	return &postgresTamanioRepository{db: db}
}

func (r *postgresTamanioRepository) Create(ctx context.Context, tamanio *entity.Tamanio) error {
	return r.db.WithContext(ctx).Create(tamanio).Error
}

func (r *postgresTamanioRepository) FindAll(ctx context.Context) ([]entity.Tamanio, error) {
	var tamanios []entity.Tamanio
	err := r.db.WithContext(ctx).Order("creado_en ASC").Find(&tamanios).Error
	return tamanios, err
}

func (r *postgresTamanioRepository) FindByID(ctx context.Context, id string) (*entity.Tamanio, error) {
	var tamanio entity.Tamanio
	err := r.db.WithContext(ctx).First(&tamanio, "id_tamanio = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &tamanio, nil
}

func (r *postgresTamanioRepository) FindBySlug(ctx context.Context, slug string) (*entity.Tamanio, error) {
	var tamanio entity.Tamanio
	err := r.db.WithContext(ctx).First(&tamanio, "slug = ?", slug).Error
	if err != nil {
		return nil, err
	}
	return &tamanio, nil
}

func (r *postgresTamanioRepository) Update(ctx context.Context, tamanio *entity.Tamanio) error {
	return r.db.WithContext(ctx).Save(tamanio).Error
}

func (r *postgresTamanioRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Tamanio{}, "id_tamanio = ?", id).Error
}
