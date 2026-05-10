package usecase

import (
	"context"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/persistence"
)

type LikeComentarioUseCase interface {
	Toggle(ctx context.Context, idUsuario, idComentario string) (bool, int64, error)
}

type likeComentarioUseCase struct {
	repo           persistence.LikeComentarioRepository
	notifUC        NotificacionUseCase
	comentarioRepo repository.ComentarioRepository
}

func NewLikeComentarioUseCase(repo persistence.LikeComentarioRepository, notifUC NotificacionUseCase, comentarioRepo repository.ComentarioRepository) LikeComentarioUseCase {
	return &likeComentarioUseCase{
		repo:           repo,
		notifUC:        notifUC,
		comentarioRepo: comentarioRepo,
	}
}

func (uc *likeComentarioUseCase) Toggle(ctx context.Context, idUsuario, idComentario string) (bool, int64, error) {
	liked, total, err := uc.repo.Toggle(ctx, idUsuario, idComentario)
	if err != nil {
		return false, 0, err
	}

	// Si el resultado es que se dio like (liked == true), enviamos notificación
	if liked {
		comentario, err := uc.comentarioRepo.FindByID(ctx, idComentario)
		if err == nil && comentario.IDUsuario != idUsuario {
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   comentario.IDUsuario,
				IDActor:     idUsuario,
				Tipo:        "LIKE",
				Mensaje:     "le dio like a tu comentario",
				EntidadTipo: "REPORTE", // Redirigimos al reporte para contexto
				IDEntidad:   comentario.IDReporteMascota,
			})
		}
	}

	return liked, total, nil
}
