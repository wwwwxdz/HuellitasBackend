package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresRefreshTokenRepository struct {
	db *gorm.DB
}

func NewPostgresRefreshTokenRepository(db *gorm.DB) repository.RefreshTokenRepository {
	return &postgresRefreshTokenRepository{db: db}
}

func (r *postgresRefreshTokenRepository) Create(ctx context.Context, token *entity.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *postgresRefreshTokenRepository) FindActiveByHash(ctx context.Context, tokenHash string) (*entity.RefreshToken, error) {
	var rt entity.RefreshToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ? AND revocado = false AND expira_en > ?", tokenHash, time.Now()).
		First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *postgresRefreshTokenRepository) RevokeByHash(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("token_hash = ?", tokenHash).
		Update("revocado", true).Error
}

func (r *postgresRefreshTokenRepository) RevokeAllByUsuario(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).
		Model(&entity.RefreshToken{}).
		Where("id_usuario = ? AND revocado = false", idUsuario).
		Update("revocado", true).Error
}
