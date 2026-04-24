package usecase

import (
	"context"
	"fmt"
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
	repo        repository.ComentarioRepository
	notifUC     NotificacionUseCase
	reporteRepo repository.ReporteMascotaRepository
}

func NewComentarioUseCase(repo repository.ComentarioRepository, notifUC NotificacionUseCase, reporteRepo repository.ReporteMascotaRepository) ComentarioUseCase {
	return &comentarioUseCase{
		repo:        repo,
		notifUC:     notifUC,
		reporteRepo: reporteRepo,
	}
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

	// --- Notificación ---
	reporte, err := uc.reporteRepo.FindByID(ctx, idReporte)
	if err == nil && reporte.IDUsuario != idUsuario {
		uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   reporte.IDUsuario,
			IDActor:     idUsuario,
			Tipo:        "COMENTARIO",
			Mensaje:     fmt.Sprintf("comentó en tu reporte de %s", reporte.Tipo),
			EntidadTipo: "REPORTE",
			IDEntidad:   idReporte,
		})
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

	// --- Notificación al dueño del comentario padre ---
	padre, err := uc.repo.FindByID(ctx, idComentarioPadre)
	if err == nil && padre.IDUsuario != idUsuario {
		uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   padre.IDUsuario,
			IDActor:     idUsuario,
			Tipo:        "RESPUESTA",
			Mensaje:     "respondió a tu comentario",
			EntidadTipo: "REPORTE", // O COMENTARIO, pero REPORTE es mejor para redirección
			IDEntidad:   idReporte,
		})
	}

	return recargado, nil
}

func (uc *comentarioUseCase) ListarPorReporte(ctx context.Context, idReporte string) ([]entity.ComentarioReporte, error) {
	return uc.repo.FindByReporte(ctx, idReporte)
}

func (uc *comentarioUseCase) Eliminar(ctx context.Context, idComentario, idUsuario string) error {
	return uc.repo.Delete(ctx, idComentario, idUsuario)
}
