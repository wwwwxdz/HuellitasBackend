package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresColorRepository struct {
	db *gorm.DB
}

func NewPostgresColorRepository(db *gorm.DB) repository.ColorRepository {
	return &postgresColorRepository{db: db}
}

func (r *postgresColorRepository) Create(ctx context.Context, color *entity.Color) error {
	return r.db.WithContext(ctx).Create(color).Error
}

func (r *postgresColorRepository) FindAll(ctx context.Context) ([]entity.Color, error) {
	var colores []entity.Color
	err := r.db.WithContext(ctx).Order("nombre ASC").Find(&colores).Error
	return colores, err
}

func (r *postgresColorRepository) FindByID(ctx context.Context, id string) (*entity.Color, error) {
	var color entity.Color
	err := r.db.WithContext(ctx).First(&color, "id_color = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &color, nil
}

func (r *postgresColorRepository) Update(ctx context.Context, color *entity.Color) error {
	return r.db.WithContext(ctx).Save(color).Error
}

func (r *postgresColorRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Color{}, "id_color = ?", id).Error
}
