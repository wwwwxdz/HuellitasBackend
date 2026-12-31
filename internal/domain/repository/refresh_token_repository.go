package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entity.RefreshToken) error
	FindActiveByHash(ctx context.Context, tokenHash string) (*entity.RefreshToken, error)
	RevokeByHash(ctx context.Context, tokenHash string) error
	RevokeAllByUsuario(ctx context.Context, idUsuario string) error
}
