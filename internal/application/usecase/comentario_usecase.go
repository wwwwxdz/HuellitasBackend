package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type ComentarioUseCase interface {
	Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	ListarPorReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error)
	Eliminar(ctx context.Context, idComentario, idUsuario string) error
}

type comentarioUseCase struct {
	repo repository.ComentarioRepository
}

func NewComentarioUseCase(repo repository.ComentarioRepository) ComentarioUseCase {
	return &comentarioUseCase{repo: repo}
}

func (uc *comentarioUseCase) Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	id, err := gonanoid.New(10)
	if err != nil {
		return nil, err
	}
	comentario := &entity.ComentarioReporte{
		IDComentario:     id,
		IDReporteMascota: idReporte,
		IDUsuario:        idUsuario,
		Contenido:        contenido,
	}
	if err := uc.repo.Create(ctx, comentario); err != nil {
		return nil, err
	}
	// Recargar con usuario
	recargado, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return comentario, nil
	}
	return recargado, nil
}

func (uc *comentarioUseCase) Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	id, err := gonanoid.New(10)
	if err != nil {
		return nil, err
	}
	comentario := &entity.ComentarioReporte{
		IDComentario:      id,
		IDReporteMascota:  idReporte,
		IDUsuario:         idUsuario,
		IDComentarioPadre: &idComentarioPadre,
		Contenido:         contenido,
	}
	if err := uc.repo.Create(ctx, comentario); err != nil {
		return nil, err
	}
	// Recargar con usuario
	recargado, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return comentario, nil
	}
	return recargado, nil
}

func (uc *comentarioUseCase) ListarPorReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error) {
	return uc.repo.FindByReporte(ctx, idReporte)
}

func (uc *comentarioUseCase) Eliminar(ctx context.Context, idComentario, idUsuario string) error {
	return uc.repo.Delete(ctx, idComentario, idUsuario)
}
