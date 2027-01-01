package repository

import (
	"context"
	"time"
	"mascotas/internal/domain/entity"
)

type ModeracionFiltros struct {
	IDModerador  string
	Accion       string
	TipoObjetivo string
	Revertido    *bool
	Search       string
	FechaInicio   *time.Time
	FechaFin      *time.Time
	Page         int
	Limit        int
}

type ModeracionRepository interface {
	Create(ctx context.Context, registro *entity.RegistroModeracion) error
	GetByID(ctx context.Context, id string) (*entity.RegistroModeracion, error)
	GetAll(ctx context.Context, filtros ModeracionFiltros) ([]entity.RegistroModeracion, int64, error)
	Revertir(ctx context.Context, id string, idRevertidor string) error
	Delete(ctx context.Context, id string) error
	EnriquecerNombresBatch(ctx context.Context, registros []entity.RegistroModeracion) error
}
