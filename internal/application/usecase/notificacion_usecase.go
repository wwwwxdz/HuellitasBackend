package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type NotificacionUseCase interface {
	CrearNotificacion(ctx context.Context, input CrearNotificacionInput) error
	ObtenerMisNotificaciones(ctx context.Context, idUsuario string, page, limit int) ([]entity.Notificacion, int64, error)
	MarcarComoLeida(ctx context.Context, idNotificacion string) error
	MarcarTodasComoLeidas(ctx context.Context, idUsuario string) error
	ObtenerConteoNoLeidas(ctx context.Context, idUsuario string) (int64, error)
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
	repo repository.NotificacionRepository
	hub  *ws.NotificationHub
}

func NewNotificacionUseCase(repo repository.NotificacionRepository, hub *ws.NotificationHub) NotificacionUseCase {
	return &notificacionUseCase{
		repo: repo,
		hub:  hub,
	}
}

func (uc *notificacionUseCase) CrearNotificacion(ctx context.Context, in CrearNotificacionInput) error {
	id, _ := gonanoid.New(10)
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
	return uc.repo.MarkAsRead(ctx, idNotificacion)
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
