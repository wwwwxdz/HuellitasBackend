package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type LikeRepository interface {
	Toggle(ctx context.Context, idUsuario, idReporte string) (liked bool, total int64, err error)
	GetEstado(ctx context.Context, idReporte, idUsuario string) (total int64, liked bool, err error)
	Count(ctx context.Context, idReporte string) (int64, error)
	UsuarioDioLike(ctx context.Context, idUsuario, idReporte string) (bool, error)
	LikesPorUsuario(ctx context.Context, idUsuario string, limit, offset int) ([]entity.LikeReporte, int64, error)
}
