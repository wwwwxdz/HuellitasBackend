package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresCodigoRegistroRepository struct {
	db *gorm.DB
}

func NewPostgresCodigoRegistroRepository(db *gorm.DB) repository.CodigoRegistroRepository {
	return &postgresCodigoRegistroRepository{db}
}

func (r *postgresCodigoRegistroRepository) Save(ctx context.Context, codigo *entity.CodigoRegistro) error {
	// GORM.Save realiza un Upsert transparente (actualiza si existe, crea si no) basándose en la primary key (Email)
	return r.db.WithContext(ctx).Save(codigo).Error
}

func (r *postgresCodigoRegistroRepository) GetByEmail(ctx context.Context, email string) (*entity.CodigoRegistro, error) {
	var codigo entity.CodigoRegistro
	if err := r.db.WithContext(ctx).First(&codigo, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &codigo, nil
}

func (r *postgresCodigoRegistroRepository) Delete(ctx context.Context, email string) error {
	return r.db.WithContext(ctx).Delete(&entity.CodigoRegistro{}, "email = ?", email).Error
}
