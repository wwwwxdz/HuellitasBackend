package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresPelajeRepository struct {
	db *gorm.DB
}

func NewPostgresPelajeRepository(db *gorm.DB) repository.PelajeRepository {
	return &postgresPelajeRepository{db: db}
}

func (r *postgresPelajeRepository) Create(ctx context.Context, pelaje *entity.Pelaje) error {
	return r.db.WithContext(ctx).Create(pelaje).Error
}

func (r *postgresPelajeRepository) FindAll(ctx context.Context) ([]entity.Pelaje, error) {
	var pelajes []entity.Pelaje
	err := r.db.WithContext(ctx).Order("creado_en ASC").Find(&pelajes).Error
	return pelajes, err
}

func (r *postgresPelajeRepository) FindByID(ctx context.Context, id string) (*entity.Pelaje, error) {
	var pelaje entity.Pelaje
	err := r.db.WithContext(ctx).First(&pelaje, "id_pelaje = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &pelaje, nil
}

func (r *postgresPelajeRepository) FindBySlug(ctx context.Context, slug string) (*entity.Pelaje, error) {
	var pelaje entity.Pelaje
	err := r.db.WithContext(ctx).First(&pelaje, "slug = ?", slug).Error
	if err != nil {
		return nil, err
	}
	return &pelaje, nil
}

func (r *postgresPelajeRepository) Update(ctx context.Context, pelaje *entity.Pelaje) error {
	return r.db.WithContext(ctx).Save(pelaje).Error
}

func (r *postgresPelajeRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Pelaje{}, "id_pelaje = ?", id).Error
}
