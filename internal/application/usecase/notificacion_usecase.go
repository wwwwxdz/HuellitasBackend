package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"

	"github.com/google/uuid"
)

type NotificacionUseCase interface {
	CrearNotificacion(ctx context.Context, input CrearNotificacionInput) error
	ObtenerMisNotificaciones(ctx context.Context, idUsuario string, page, limit int) ([]entity.Notificacion, int64, error)
	MarcarComoLeida(ctx context.Context, idNotificacion string) error
	MarcarTodasComoLeidas(ctx context.Context, idUsuario string) error
	ObtenerConteoNoLeidas(ctx context.Context, idUsuario string) (int64, error)
	OcultarNotificacion(ctx context.Context, idNotificacion string) error
	EliminarNotificacion(ctx context.Context, idNotificacion string) error
}

type CrearNotificacionInput struct {
	IDUsuario   string
	IDActor     string
	Tipo        string
	Mensaje     string
	EntidadTipo string
	IDEntidad   string
}

type notificacionUseCase struct {
	repo        repository.NotificacionRepository
	usuarioRepo repository.UsuarioRepository
	hub         *ws.NotificationHub
}

func NewNotificacionUseCase(repo repository.NotificacionRepository, usuarioRepo repository.UsuarioRepository, hub *ws.NotificationHub) NotificacionUseCase {
	return &notificacionUseCase{
		repo:        repo,
		usuarioRepo: usuarioRepo,
		hub:         hub,
	}
}

func (uc *notificacionUseCase) CrearNotificacion(ctx context.Context, in CrearNotificacionInput) error {
	id := uuid.New().String()
	notif := &entity.Notificacion{
		IDNotificacion: id,
		IDUsuario:      in.IDUsuario,
		IDActor:        in.IDActor,
		Tipo:           in.Tipo,
		Mensaje:        in.Mensaje,
		EntidadTipo:    in.EntidadTipo,
		IDEntidad:      in.IDEntidad,
	}

	if err := uc.repo.Create(ctx, notif); err != nil {
		return err
	}

	// Poblamos el actor para que el WebSocket lleve la info completa (foto, nombre)
	if notif.IDActor != "" {
		actor, err := uc.usuarioRepo.GetByID(ctx, notif.IDActor)
		if err == nil && actor != nil {
			notif.Actor = *actor
		}
	}

	// Enviar por WebSocket si el usuario está conectado
	uc.hub.NotificarUsuario(in.IDUsuario, ws.NotificacionWSMessage{
		Tipo:    "NOTIFICACION",
		Payload: notif,
	})

	// También enviar el conteo actualizado
	count, _ := uc.repo.GetUnreadCount(ctx, in.IDUsuario)
	uc.hub.NotificarUsuario(in.IDUsuario, ws.NotificacionWSMessage{
		Tipo:    "CONTEO",
		Payload: count,
	})

	return nil
}

func (uc *notificacionUseCase) ObtenerMisNotificaciones(ctx context.Context, idUsuario string, page, limit int) ([]entity.Notificacion, int64, error) {
	offset := (page - 1) * limit
	return uc.repo.FindAllByUser(ctx, idUsuario, limit, offset)
}

func (uc *notificacionUseCase) MarcarComoLeida(ctx context.Context, idNotificacion string) error {
	// Primero obtenemos el id_usuario de esa notificación para luego empujar el conteo
	notif, err := uc.repo.GetByID(ctx, idNotificacion)
	if err != nil {
		return err
	}
	if err := uc.repo.MarkAsRead(ctx, idNotificacion); err != nil {
		return err
	}
	// Empujar conteo actualizado a todas las sesiones WS del usuario
	if count, err := uc.repo.GetUnreadCount(ctx, notif.IDUsuario); err == nil {
		uc.hub.NotificarUsuario(notif.IDUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
	return nil
}

func (uc *notificacionUseCase) MarcarTodasComoLeidas(ctx context.Context, idUsuario string) error {
	if err := uc.repo.MarkAllAsRead(ctx, idUsuario); err != nil {
		return err
	}
	
	// Enviar conteo 0 por WS
	uc.hub.NotificarUsuario(idUsuario, ws.NotificacionWSMessage{
		Tipo:    "CONTEO",
		Payload: 0,
	})
	
	return nil
}

func (uc *notificacionUseCase) ObtenerConteoNoLeidas(ctx context.Context, idUsuario string) (int64, error) {
	return uc.repo.GetUnreadCount(ctx, idUsuario)
}

func (uc *notificacionUseCase) OcultarNotificacion(ctx context.Context, idNotificacion string) error {
	// Obtener id_usuario antes de ocultar para sincronizar conteo por WS
	notif, err := uc.repo.GetByID(ctx, idNotificacion)
	if err != nil {
		return err
	}
	if err := uc.repo.SoftDelete(ctx, idNotificacion); err != nil {
		return err
	}
	if count, err := uc.repo.GetUnreadCount(ctx, notif.IDUsuario); err == nil {
		uc.hub.NotificarUsuario(notif.IDUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
	return nil
}

func (uc *notificacionUseCase) EliminarNotificacion(ctx context.Context, idNotificacion string) error {
	notif, err := uc.repo.GetByID(ctx, idNotificacion)
	if err != nil {
		return err
	}
	if err := uc.repo.HardDelete(ctx, idNotificacion); err != nil {
		return err
	}
	if count, err := uc.repo.GetUnreadCount(ctx, notif.IDUsuario); err == nil {
		uc.hub.NotificarUsuario(notif.IDUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
	return nil
}
