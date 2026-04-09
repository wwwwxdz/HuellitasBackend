package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type UsuarioRepository interface {
	Create(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetByEmail(ctx context.Context, email string) (*entity.Usuario, error)
	GetAll(ctx context.Context) ([]entity.Usuario, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
}
