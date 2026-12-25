package repository

import "context"

type LikeComentarioRepository interface {
	Toggle(ctx context.Context, idUsuario, idComentario string) (liked bool, total int64, err error)
	GetEstado(ctx context.Context, idComentario, idUsuario string) (total int64, liked bool, err error)
	Count(ctx context.Context, idComentario string) (int64, error)
	UsuarioDioLike(ctx context.Context, idUsuario, idComentario string) (bool, error)
}
