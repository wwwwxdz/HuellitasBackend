package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrContenidoVacio          = errors.New("el contenido del comentario no puede estar vacío")
	ErrComentarioPadreInvalido = errors.New("el comentario padre no existe o no pertenece a este reporte")
)

const (
	defaultComentariosPageLimit = 20
	maxComentariosPageLimit     = 100
)

type ComentarioUseCase interface {
	Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error)
	ListarPorReporte(ctx context.Context, idReporte, idUsuario string, page, limit int) ([]entity.ComentarioReporte, int64, error)
	Eliminar(ctx context.Context, idReporte, idComentario, idUsuario, rol string) error
}

type comentarioUseCase struct {
	repo           repository.ComentarioRepository
	notifUC        NotificacionUseCase
	reporteRepo    repository.ReporteMascotaRepository
	usuarioRepo    repository.UsuarioRepository
	moderacionRepo repository.ModeracionRepository
}

func NewComentarioUseCase(repo repository.ComentarioRepository, notifUC NotificacionUseCase, reporteRepo repository.ReporteMascotaRepository, usuarioRepo repository.UsuarioRepository, moderacionRepo repository.ModeracionRepository) ComentarioUseCase {
	return &comentarioUseCase{
		repo:           repo,
		notifUC:        notifUC,
		reporteRepo:    reporteRepo,
		usuarioRepo:    usuarioRepo,
		moderacionRepo: moderacionRepo,
	}
}

func (uc *comentarioUseCase) Comentar(ctx context.Context, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	contenidoLimpio := strings.TrimSpace(contenido)
	if contenidoLimpio == "" {
		return nil, ErrContenidoVacio
	}

	reporte, err := uc.reporteRepo.FindBasicByID(ctx, idReporte)
	if err != nil || reporte == nil {
		return nil, ErrReporteNoEncontrado
	}

	activeOrg := entity.ActiveOrganizacionFromContext(ctx)
	comentario := &entity.ComentarioReporte{
		IDReporteMascota: idReporte,
		IDUsuario:        idUsuario,
		Contenido:        contenidoLimpio,
		Respuestas:       []entity.ComentarioReporte{},
	}
	if activeOrg != nil {
		orgID := activeOrg.IDOrganizacion
		comentario.IDOrganizacion = &orgID
		comentario.Organizacion = activeOrg
	}
	if err := uc.repo.Create(ctx, comentario); err != nil {
		return nil, err
	}

	targetOrgID := ""
	if reporte.IDOrganizacion != nil {
		targetOrgID = strings.TrimSpace(*reporte.IDOrganizacion)
	}
	sameOrgActor := activeOrg != nil && targetOrgID != "" && activeOrg.IDOrganizacion == targetOrgID
	shouldNotifyReportOwner := (targetOrgID != "" && !sameOrgActor) || (targetOrgID == "" && reporte.IDUsuario != idUsuario)

	if shouldNotifyReportOwner {
		mensaje := "comentó en tu reporte"
		if especie := strings.TrimSpace(reporte.Especie.Nombre); especie != "" {
			mensaje = fmt.Sprintf("comentó en tu reporte de %s", especie)
		}
		actorID := idUsuario
		if activeOrg != nil {
			actorID = ""
			mensaje = fmt.Sprintf("%s %s", activeOrg.Nombre, mensaje)
		}
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:      reporte.IDUsuario,
			IDOrganizacion: targetOrgID,
			IDActor:        actorID,
			Tipo:           entity.NotifTipoComentario,
			Mensaje:        mensaje,
			EntidadTipo:    entity.NotifEntidadReporte,
			IDEntidad:      idReporte,
		})
	}

	go uc.notificarMenciones(idUsuario, contenidoLimpio, entity.NotifEntidadReporte, idReporte)

	return comentario, nil
}

func (uc *comentarioUseCase) Responder(ctx context.Context, idComentarioPadre, idReporte, idUsuario, contenido string) (*entity.ComentarioReporte, error) {
	contenidoLimpio := strings.TrimSpace(contenido)
	if contenidoLimpio == "" {
		return nil, ErrContenidoVacio
	}

	reporte, err := uc.reporteRepo.FindBasicByID(ctx, idReporte)
	if err != nil || reporte == nil {
		return nil, ErrReporteNoEncontrado
	}

	padre, err := uc.repo.FindByID(ctx, idComentarioPadre)
	if err != nil || padre == nil || padre.IDReporteMascota != idReporte {
		return nil, ErrComentarioPadreInvalido
	}

	activeOrg := entity.ActiveOrganizacionFromContext(ctx)
	comentario := &entity.ComentarioReporte{
		IDReporteMascota:  idReporte,
		IDUsuario:         idUsuario,
		IDComentarioPadre: &idComentarioPadre,
		Contenido:         contenidoLimpio,
		Respuestas:        []entity.ComentarioReporte{},
	}
	if activeOrg != nil {
		orgID := activeOrg.IDOrganizacion
		comentario.IDOrganizacion = &orgID
		comentario.Organizacion = activeOrg
	}
	if err := uc.repo.Create(ctx, comentario); err != nil {
		return nil, err
	}

	padreOrgID := ""
	if padre.IDOrganizacion != nil {
		padreOrgID = strings.TrimSpace(*padre.IDOrganizacion)
	}
	sameOrgReply := activeOrg != nil && padreOrgID != "" && activeOrg.IDOrganizacion == padreOrgID
	shouldNotifyParent := (padreOrgID != "" && !sameOrgReply) || (padreOrgID == "" && padre.IDUsuario != idUsuario)

	if shouldNotifyParent {
		actorID := idUsuario
		mensaje := "respondió a tu comentario"
		if activeOrg != nil {
			actorID = ""
			mensaje = fmt.Sprintf("%s respondió a tu comentario", activeOrg.Nombre)
		}
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:      padre.IDUsuario,
			IDOrganizacion: padreOrgID,
			IDActor:        actorID,
			Tipo:           entity.NotifTipoRespuesta,
			Mensaje:        mensaje,
			EntidadTipo:    entity.NotifEntidadReporte,
			IDEntidad:      idReporte,
		})
	}

	go uc.notificarMenciones(idUsuario, contenidoLimpio, entity.NotifEntidadReporte, idReporte)

	return comentario, nil
}

func (uc *comentarioUseCase) ListarPorReporte(ctx context.Context, idReporte, idUsuario string, page, limit int) ([]entity.ComentarioReporte, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = defaultComentariosPageLimit
	} else if limit > maxComentariosPageLimit {
		limit = maxComentariosPageLimit
	}
	offset := (page - 1) * limit

	return uc.repo.FindByReporte(ctx, idReporte, idUsuario, limit, offset)
}

func (uc *comentarioUseCase) Eliminar(ctx context.Context, idReporte, idComentario, idUsuario, rol string) error {
	if rol == "admin" || rol == "moderator" || rol == "moderador" {
		if err := uc.repo.DeleteByModeradorEnReporte(ctx, idReporte, idComentario); err != nil {
			return err
		}
		if uc.moderacionRepo != nil {
			_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
				IDModeracion:       uuid.New().String(),
				IDUsuarioModerador: idUsuario,
				Accion:             entity.AccionEliminarComentario,
				TipoObjetivo:       entity.ObjetivoComentario,
				IDObjetivo:         idComentario,
				Razon:              "Eliminación de comentario por moderación",
			})
		}
		return nil
	}
	return uc.repo.Delete(ctx, idReporte, idComentario, idUsuario)
}

func (uc *comentarioUseCase) notificarMenciones(idActor, contenido, entidadTipo, idEntidad string) {
	nombres := ExtraerMenciones(contenido)
	if len(nombres) == 0 {
		return
	}

	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usuarios, err := uc.usuarioRepo.GetByNames(bgCtx, nombres)
	if err != nil || len(usuarios) == 0 {
		return
	}

	destinatarios := make([]DestinatarioNotificacion, 0, len(usuarios))
	for _, u := range usuarios {
		if u.IDUsuario == idActor {
			continue
		}
		prefs := u.PreferenciasNotificacion
		destinatarios = append(destinatarios, DestinatarioNotificacion{
			IDUsuario:    u.IDUsuario,
			FCMToken:     u.FCMToken,
			Preferencias: &prefs,
		})
	}
	if len(destinatarios) == 0 {
		return
	}

	_ = uc.notifUC.CrearNotificacionesEnLote(bgCtx, CrearNotificacionesLoteInput{
		Destinatarios: destinatarios,
		IDActor:       idActor,
		Tipo:          entity.NotifTipoMencion,
		Mensaje:       "te mencionó en un comentario",
		EntidadTipo:   entidadTipo,
		IDEntidad:     idEntidad,
	})
}
