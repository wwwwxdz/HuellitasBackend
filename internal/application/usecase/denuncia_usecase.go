package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type DenunciaUseCase interface {
	Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error)
	GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error)
	GetByID(ctx context.Context, id string) (*entity.Denuncia, error)
	UpdateEstado(ctx context.Context, id string, estado string) error
}

type CrearDenunciaInput struct {
	TipoObjetivo string
	IDObjetivo   string
	Motivo       string
	Descripcion  string
}

type denunciaUseCase struct {
	repo repository.DenunciaRepository
}

func NewDenunciaUseCase(repo repository.DenunciaRepository) DenunciaUseCase {
	return &denunciaUseCase{repo: repo}
}

func (uc *denunciaUseCase) Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error) {
	// Evitar denuncias duplicadas del mismo usuario sobre el mismo objetivo
	existe, err := uc.repo.ExisteDenuncia(ctx, idDenunciante, req.TipoObjetivo, req.IDObjetivo)
	if err != nil {
		return nil, err
	}
	if existe {
		return nil, errors.New("ya has denunciado este contenido anteriormente")
	}

	id, err := gonanoid.New(10)
	if err != nil {
		return nil, err
	}

	denuncia := &entity.Denuncia{
		IDDenuncia:    id,
		IDDenunciante: idDenunciante,
		TipoObjetivo:  req.TipoObjetivo,
		IDObjetivo:    req.IDObjetivo,
		Motivo:        req.Motivo,
		Descripcion:   req.Descripcion,
		Estado:        entity.DenunciaPendiente,
	}

	if err := uc.repo.Create(ctx, denuncia); err != nil {
		return nil, err
	}

	// Recargar con relaciones
	return uc.repo.GetByID(ctx, id)
}

func (uc *denunciaUseCase) GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error) {
	return uc.repo.GetAll(ctx, filtros)
}

func (uc *denunciaUseCase) GetByID(ctx context.Context, id string) (*entity.Denuncia, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *denunciaUseCase) UpdateEstado(ctx context.Context, id string, estado string) error {
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("denuncia no encontrada")
	}
	return uc.repo.UpdateEstado(ctx, id, estado)
}
