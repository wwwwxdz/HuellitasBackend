package usecase

import (
	"context"
	"fmt"
	"log"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"github.com/google/uuid"
)

type ComentarioUseCase interface {
	Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	ListarPorReporte(ctx context.Context, idReporte, idUsuario string) ([]entity.ComentarioReporte, error)
	Eliminar(ctx context.Context, idComentario, idUsuario, rol string) error
}

type comentarioUseCase struct {
	repo        repository.ComentarioRepository
	notifUC     NotificacionUseCase
	reporteRepo repository.ReporteMascotaRepository
	usuarioRepo repository.UsuarioRepository
}

func NewComentarioUseCase(repo repository.ComentarioRepository, notifUC NotificacionUseCase, reporteRepo repository.ReporteMascotaRepository, usuarioRepo repository.UsuarioRepository) ComentarioUseCase {
	return &comentarioUseCase{
		repo:        repo,
		notifUC:     notifUC,
		reporteRepo: reporteRepo,
		usuarioRepo: usuarioRepo,
	}
}

func (uc *comentarioUseCase) Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	id := uuid.New().String()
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
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   reporte.IDUsuario,
			IDActor:     idUsuario,
			Tipo:        "COMENTARIO",
			Mensaje:     fmt.Sprintf("comentó en tu reporte de %s", reporte.Especie.Nombre),
			EntidadTipo: "REPORTE",
			IDEntidad:   idReporte,
		})
	}

	// --- Menciones ---
	uc.notificarMenciones(ctx, idUsuario, contenido, "REPORTE", idReporte)

	return recargado, nil
}

func (uc *comentarioUseCase) Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	id := uuid.New().String()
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
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   padre.IDUsuario,
			IDActor:     idUsuario,
			Tipo:        "RESPUESTA",
			Mensaje:     "respondió a tu comentario",
			EntidadTipo: "REPORTE", // O COMENTARIO, pero REPORTE es mejor para redirección
			IDEntidad:   idReporte,
		})
	}

	// --- Menciones ---
	uc.notificarMenciones(ctx, idUsuario, contenido, "REPORTE", idReporte)

	return recargado, nil
}

func (uc *comentarioUseCase) ListarPorReporte(ctx context.Context, idReporte, idUsuario string) ([]entity.ComentarioReporte, error) {
	return uc.repo.FindByReporte(ctx, idReporte, idUsuario)
}

func (uc *comentarioUseCase) Eliminar(ctx context.Context, idComentario, idUsuario, rol string) error {
	// Si es admin o moderador, puede eliminar cualquier comentario
	if rol == "admin" || rol == "moderador" {
		return uc.repo.DeleteByModerador(ctx, idComentario)
	}

	// Si no, solo puede eliminar si es el autor
	return uc.repo.Delete(ctx, idComentario, idUsuario)
}
func (uc *comentarioUseCase) notificarMenciones(_ context.Context, idActor, contenido, entidadTipo, idEntidad string) {
	nombres := ExtraerMenciones(contenido)
	log.Printf("[MENCIONES] Iniciando procesamiento para actor %s. Contenido: %q. Nombres extraídos: %v", idActor, contenido, nombres)
	if len(nombres) == 0 {
		return
	}

	// Crear contexto propio para evitar cancelaciones del request principal
	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usuarios, err := uc.usuarioRepo.GetByNames(bgCtx, nombres)
	if err != nil {
		log.Printf("[MENCIONES] Error al obtener usuarios de la DB por nombres %v: %v", nombres, err)
		return
	}
	log.Printf("[MENCIONES] Usuarios encontrados en DB: %d", len(usuarios))

	for _, u := range usuarios {
		if u.IDUsuario == idActor {
			log.Printf("[MENCIONES] Saltando notificación para actor %s (mismo creador)", u.Nombre)
			continue
		}

		log.Printf("[MENCIONES] Intentando crear notificación de mención para %s (ID: %s)", u.Nombre, u.IDUsuario)
		err := uc.notifUC.CrearNotificacion(bgCtx, CrearNotificacionInput{
			IDUsuario:   u.IDUsuario,
			IDActor:     idActor,
			Tipo:        "MENCION",
			Mensaje:     "te mencionó en un comentario",
			EntidadTipo: entidadTipo,
			IDEntidad:   idEntidad,
		})
		if err != nil {
			log.Printf("[MENCIONES] ❌ Error al crear notificación de mención para %s (ID: %s): %v", u.Nombre, u.IDUsuario, err)
		} else {
			log.Printf("[MENCIONES] ✅ Notificación de mención creada exitosamente para %s (ID: %s)", u.Nombre, u.IDUsuario)
		}
	}
}
