package usecase

import (
	"context"
	"fmt"
	"mascotas/internal/domain/repository"
)

type LikeUseCase interface {
	Toggle(ctx context.Context, idUsuario, idReporte string) (bool, int64, error)
}

type likeUseCase struct {
	repo        repository.LikeRepository
	notifUC     NotificacionUseCase
	reporteRepo repository.ReporteMascotaRepository
}

func NewLikeUseCase(repo repository.LikeRepository, notifUC NotificacionUseCase, reporteRepo repository.ReporteMascotaRepository) LikeUseCase {
	return &likeUseCase{
		repo:        repo,
		notifUC:     notifUC,
		reporteRepo: reporteRepo,
	}
}

func (uc *likeUseCase) Toggle(ctx context.Context, idUsuario, idReporte string) (bool, int64, error) {
	liked, total, err := uc.repo.Toggle(ctx, idUsuario, idReporte)
	if err != nil {
		return false, 0, err
	}

	// Si el resultado es que se dio like (liked == true), enviamos notificación
	if liked {
		reporte, err := uc.reporteRepo.FindByID(ctx, idReporte)
		if err == nil && reporte.IDUsuario != idUsuario {
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   reporte.IDUsuario,
				IDActor:     idUsuario,
				Tipo:        "LIKE",
				Mensaje:     fmt.Sprintf("le dio like a tu reporte de %s", reporte.Especie.Nombre),
				EntidadTipo: "REPORTE",
				IDEntidad:   idReporte,
			})
		}
	}

	return liked, total, nil
}
