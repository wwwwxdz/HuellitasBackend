package usecase

import (
	"context"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"
)

const (
	likeNotificationCooldown = 10 * time.Minute
	defaultLikesPageLimit    = 20
	maxLikesPageLimit        = 100
)

type LikeUseCase interface {
	Toggle(ctx context.Context, idUsuario, idReporte string) (liked bool, total int64, err error)
	GetLikes(ctx context.Context, idReporte, idUsuario string) (total int64, liked bool, err error)
	LikesPorUsuario(ctx context.Context, idUsuario string, page, limit int) ([]entity.LikeReporte, int64, error)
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

	// Si el resultado es que se dio like, notificamos al autor evitando spam (deduplicado)
	if liked {
		activeOrg := entity.ActiveOrganizacionFromContext(ctx)
		reporte, err := uc.reporteRepo.FindByID(ctx, idReporte)
		if err == nil && reporte != nil {
			targetOrgID := ""
			if reporte.IDOrganizacion != nil {
				targetOrgID = *reporte.IDOrganizacion
			}
			sameOrg := activeOrg != nil && targetOrgID != "" && activeOrg.IDOrganizacion == targetOrgID
			shouldNotify := (targetOrgID != "" && !sameOrg) || (targetOrgID == "" && reporte.IDUsuario != idUsuario)
			if shouldNotify {
				actorID := idUsuario
				mensaje := fmt.Sprintf("le dio like a tu reporte de %s", reporte.Especie.Nombre)
				if activeOrg != nil {
					actorID = ""
					mensaje = fmt.Sprintf("A %s le gustó tu reporte de %s", activeOrg.Nombre, reporte.Especie.Nombre)
				}
				_ = uc.notifUC.CrearNotificacionDeduplicada(ctx, CrearNotificacionInput{
					IDUsuario:      reporte.IDUsuario,
					IDOrganizacion: targetOrgID,
					IDActor:        actorID,
					Tipo:           entity.NotifTipoLike,
					Mensaje:        mensaje,
					EntidadTipo:    entity.NotifEntidadReporte,
					IDEntidad:      idReporte,
				}, likeNotificationCooldown)
			}
		}
	}

	return liked, total, nil
}

func (uc *likeUseCase) GetLikes(ctx context.Context, idReporte, idUsuario string) (int64, bool, error) {
	return uc.repo.GetEstado(ctx, idReporte, idUsuario)
}

func (uc *likeUseCase) LikesPorUsuario(ctx context.Context, idUsuario string, page, limit int) ([]entity.LikeReporte, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = defaultLikesPageLimit
	} else if limit > maxLikesPageLimit {
		limit = maxLikesPageLimit
	}
	offset := (page - 1) * limit

	return uc.repo.LikesPorUsuario(ctx, idUsuario, limit, offset)
}
