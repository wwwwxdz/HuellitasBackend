package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type LikeRepository interface {
	Toggle(ctx context.Context, idUsuario, idReporte string) (liked bool, total int64, err error)
	Count(ctx context.Context, idReporte string) (int64, error)
	UsuarioDioLike(ctx context.Context, idUsuario, idReporte string) (bool, error)
	LikesPorUsuario(ctx context.Context, idUsuario string) ([]entity.LikeReporte, error)
}
