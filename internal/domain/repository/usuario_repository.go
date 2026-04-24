package repository

import (
	"context"
	"mascotas/internal/domain/entity"
	"time"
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
	UpdateBaneadoStatus(ctx context.Context, id string, estaBaneado bool) error
	UpdateActivo(ctx context.Context, id string, activo bool) error
	UpdateUltimoPing(ctx context.Context, id string) error
	DesactivarInactivos(ctx context.Context, timeout time.Duration) error
	UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error
	Delete(ctx context.Context, id string) error
}

type UsuarioStats struct {
	Total       int64 `gorm:"column:total"`
	Activos     int64 `gorm:"column:activos"`
	Inactivos   int64 `gorm:"column:inactivos"`
	Baneados    int64 `gorm:"column:baneados"`
	Desbaneados int64 `gorm:"column:desbaneados"`
	Admins      int64 `gorm:"column:admins"`
	Moderators  int64 `gorm:"column:moderators"`
}
