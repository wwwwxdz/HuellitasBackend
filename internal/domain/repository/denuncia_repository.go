package repository

import (
	"context"
	"time"
	"mascotas/internal/domain/entity"
)

type DenunciaFiltros struct {
	TipoObjetivo  string
	IDObjetivo    string
	Estado        string
	IDDenunciante string
	Search        string
	FechaInicio   *time.Time
	FechaFin      *time.Time
	Page          int
	Limit         int
}

type DenunciaRepository interface {
	Create(ctx context.Context, denuncia *entity.Denuncia) error
	GetByID(ctx context.Context, id string) (*entity.Denuncia, error)
	GetAll(ctx context.Context, filtros DenunciaFiltros) ([]entity.Denuncia, int64, error)
	// Verifica si el usuario ya denunció ese objetivo (evita duplicados)
	ExisteDenuncia(ctx context.Context, idDenunciante, tipoObjetivo, idObjetivo string) (bool, error)
	UpdateEstado(ctx context.Context, id string, estado string) error
	EnriquecerBatch(ctx context.Context, denuncias []entity.Denuncia) error
}
