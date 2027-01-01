package usecase

import (
	"context"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

type LikeComentarioUseCase interface {
	Toggle(ctx context.Context, idUsuario, idComentario string) (liked bool, total int64, err error)
	GetLikes(ctx context.Context, idComentario, idUsuario string) (total int64, liked bool, err error)
}

type likeComentarioUseCase struct {
	repo           repository.LikeComentarioRepository
	notifUC        NotificacionUseCase
	comentarioRepo repository.ComentarioRepository
}

func NewLikeComentarioUseCase(repo repository.LikeComentarioRepository, notifUC NotificacionUseCase, comentarioRepo repository.ComentarioRepository) LikeComentarioUseCase {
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

	// Si el resultado es que se dio like, notificamos al autor evitando spam (deduplicado)
	if liked {
		activeOrg := entity.ActiveOrganizacionFromContext(ctx)
		comentario, err := uc.comentarioRepo.FindByID(ctx, idComentario)
		if err == nil && comentario != nil && comentario.IDUsuario != idUsuario {
			actorID := idUsuario
			mensaje := "le dio like a tu comentario"
			if activeOrg != nil {
				actorID = ""
				mensaje = fmt.Sprintf("A %s le gustó tu comentario", activeOrg.Nombre)
			}
			_ = uc.notifUC.CrearNotificacionDeduplicada(ctx, CrearNotificacionInput{
				IDUsuario:   comentario.IDUsuario,
				IDActor:     actorID,
				Tipo:        entity.NotifTipoLike,
				Mensaje:     mensaje,
				EntidadTipo: entity.NotifEntidadReporte,
				IDEntidad:   comentario.IDReporteMascota,
			}, likeNotificationCooldown)
		}
	}

	return liked, total, nil
}

func (uc *likeComentarioUseCase) GetLikes(ctx context.Context, idComentario, idUsuario string) (int64, bool, error) {
	return uc.repo.GetEstado(ctx, idComentario, idUsuario)
}
