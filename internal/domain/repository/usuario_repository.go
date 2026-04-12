package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type UsuarioFilters struct {
	Search    string
	Rol       string
	Estado    string
	Periodo   string
	StartDate string // formato YYYY-MM-DD
	EndDate   string // formato YYYY-MM-DD
}

type UsuarioRepository interface {
	Create(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetByEmail(ctx context.Context, email string) (*entity.Usuario, error)
	GetAll(ctx context.Context, limit, offset int, filters UsuarioFilters) ([]entity.Usuario, int64, error)
	GetStats(ctx context.Context) (UsuarioStats, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
	Delete(ctx context.Context, id string) error
}

type UsuarioStats struct {
	Total       int64
	Activos     int64
	Inactivos   int64
	Baneados    int64
	Desbaneados int64
}
