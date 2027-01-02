package usecase

import (
	"context"
	"errors"
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	domainService "mascotas/internal/domain/service"
	"mascotas/internal/infrastructure/ws"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotificacionNoEncontrada = errors.New("notificación no encontrada")

type NotificacionUseCase interface {
	CrearNotificacion(ctx context.Context, input CrearNotificacionInput) error
	CrearNotificacionDeduplicada(ctx context.Context, input CrearNotificacionInput, ventana time.Duration) error
	CrearNotificacionesEnLote(ctx context.Context, input CrearNotificacionesLoteInput) error
	ObtenerMisNotificaciones(ctx context.Context, idUsuario string, page, limit int) ([]entity.Notificacion, int64, error)
	MarcarComoLeida(ctx context.Context, idNotificacion, idUsuario string) error
	MarcarTodasComoLeidas(ctx context.Context, idUsuario string) error
	ObtenerConteoNoLeidas(ctx context.Context, idUsuario string) (int64, error)
	OcultarNotificacion(ctx context.Context, idNotificacion, idUsuario string) error
	EliminarNotificacion(ctx context.Context, idNotificacion, idUsuario string) error
	OcultarTodasNotificaciones(ctx context.Context, idUsuario string) error
}

type CrearNotificacionInput struct {
	IDUsuario      string
	IDOrganizacion string
	IDActor        string
	Tipo           string
	Mensaje        string
	EntidadTipo    string
	IDEntidad      string
}

type DestinatarioNotificacion struct {
	IDUsuario    string
	FCMToken     string
	Preferencias *entity.PreferenciasNotificacion
}

type CrearNotificacionesLoteInput struct {
	Destinatarios []DestinatarioNotificacion
	IDActor       string
	Tipo          string
	Mensaje       string
	EntidadTipo   string
	IDEntidad     string
}

type notificacionUseCase struct {
	repo        repository.NotificacionRepository
	usuarioRepo repository.UsuarioRepository
	pushService domainService.PushNotificationService
	hub         *ws.NotificationHub
}

func NewNotificacionUseCase(
	repo repository.NotificacionRepository,
	usuarioRepo repository.UsuarioRepository,
	pushService domainService.PushNotificationService,
	hub *ws.NotificationHub,
) NotificacionUseCase {
	return &notificacionUseCase{
		repo:        repo,
		usuarioRepo: usuarioRepo,
		pushService: pushService,
		hub:         hub,
	}
}

func toNullableUUID(val string) *string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeTipo(tipo string) string {
	return strings.ToUpper(strings.TrimSpace(tipo))
}

func buildPushMessage(tipo, mensaje, entidadTipo, idEntidad string) domainService.PushMessage {
	return domainService.PushMessage{
		Titulo:    entity.NotificacionTituloPush(tipo),
		Cuerpo:    mensaje,
		Prioridad: entity.NotificacionPrioridad(tipo),
		Data: map[string]string{
			"tipo":         tipo,
			"entidad_tipo": entidadTipo,
			"id_entidad":   idEntidad,
			"click_action": "FLUTTER_NOTIFICATION_CLICK",
		},
	}
}

func (uc *notificacionUseCase) CrearNotificacion(ctx context.Context, in CrearNotificacionInput) error {
	orgID := strings.TrimSpace(in.IDOrganizacion)
	if orgID == "" {
		if in.IDUsuario == "" || (in.IDActor != "" && in.IDActor == in.IDUsuario) {
			return nil
		}
	} else if in.IDUsuario == "" {
		return nil
	}

	tipo := normalizeTipo(in.Tipo)
	entidadTipo := normalizeTipo(in.EntidadTipo)

	// Verificar preferencias del destinatario solo en notificaciones personales
	var fcmToken string
	if orgID == "" {
		if targetUser, err := uc.usuarioRepo.GetBasicByID(ctx, in.IDUsuario); err == nil && targetUser != nil {
			if !targetUser.PreferenciasNotificacion.PermiteTipo(tipo) {
				return nil
			}
			fcmToken = targetUser.FCMToken
		}
	}

	notif := &entity.Notificacion{
		IDNotificacion: uuid.New().String(),
		IDUsuario:      in.IDUsuario,
		IDOrganizacion: toNullableUUID(orgID),
		IDActor:        toNullableUUID(in.IDActor),
		Tipo:           tipo,
		Mensaje:        in.Mensaje,
		EntidadTipo:    entidadTipo,
		IDEntidad:      toNullableUUID(in.IDEntidad),
		CreadoEn:       time.Now(),
	}

	if err := uc.repo.Create(ctx, notif); err != nil {
		return err
	}

	if orgID != "" {
		if uc.hub != nil && uc.hub.IsOrgConnected(orgID) {
			if in.IDActor != "" {
				if actor, err := uc.usuarioRepo.GetBasicByID(ctx, in.IDActor); err == nil && actor != nil {
					notif.Actor = *actor
				}
			}
			uc.hub.NotificarOrganizacion(orgID, ws.NotificacionWSMessage{
				Tipo:    "NOTIFICACION",
				Payload: dto.ToNotificacionDTO(*notif),
			})
			if count, err := uc.repo.GetUnreadCountByOrganizacion(ctx, orgID); err == nil {
				uc.hub.NotificarOrganizacion(orgID, ws.NotificacionWSMessage{
					Tipo:    "CONTEO",
					Payload: count,
				})
			}
		}
		return nil
	}

	// Solo consultamos actor y conteo WS si el destinatario tiene una sesión WebSocket activa
	if uc.hub != nil && uc.hub.IsConnected(in.IDUsuario) {
		if in.IDActor != "" {
			if actor, err := uc.usuarioRepo.GetBasicByID(ctx, in.IDActor); err == nil && actor != nil {
				notif.Actor = *actor
			}
		}

		uc.hub.NotificarUsuario(in.IDUsuario, ws.NotificacionWSMessage{
			Tipo:    "NOTIFICACION",
			Payload: dto.ToNotificacionDTO(*notif),
		})

		if count, err := uc.repo.GetUnreadCount(ctx, in.IDUsuario); err == nil {
			uc.hub.NotificarUsuario(in.IDUsuario, ws.NotificacionWSMessage{
				Tipo:    "CONTEO",
				Payload: count,
			})
		}
	}

	// Enviar Push FCM en segundo plano solo si el destinatario tiene token registrado
	if uc.pushService != nil && strings.TrimSpace(fcmToken) != "" {
		pushMsg := buildPushMessage(tipo, in.Mensaje, entidadTipo, in.IDEntidad)
		go uc.enviarPushIndividualConToken(in.IDUsuario, fcmToken, pushMsg)
	}

	return nil
}

// CrearNotificacionDeduplicada evita spam cuando una misma interacción (ej. like/unlike/like)
// ocurre repetidamente dentro de la ventana de tiempo indicada.
func (uc *notificacionUseCase) CrearNotificacionDeduplicada(ctx context.Context, in CrearNotificacionInput, ventana time.Duration) error {
	if ventana > 0 && in.IDEntidad != "" {
		since := time.Now().Add(-ventana)
		var (
			exists bool
			err    error
		)
		if orgID := strings.TrimSpace(in.IDOrganizacion); orgID != "" {
			exists, err = uc.repo.ExistsRecentForOrg(ctx, orgID, in.IDActor, normalizeTipo(in.Tipo), in.IDEntidad, since)
		} else {
			exists, err = uc.repo.ExistsRecent(ctx, in.IDUsuario, in.IDActor, normalizeTipo(in.Tipo), in.IDEntidad, since)
		}
		if err == nil && exists {
			return nil
		}
	}
	return uc.CrearNotificacion(ctx, in)
}

// CrearNotificacionesEnLote inserta en batch, notifica por WebSocket solo a los conectados
// en una sola consulta de conteos y dispara FCM en multicast (lotes de 500 tokens).
func (uc *notificacionUseCase) CrearNotificacionesEnLote(ctx context.Context, in CrearNotificacionesLoteInput) error {
	if len(in.Destinatarios) == 0 {
		return nil
	}

	tipo := normalizeTipo(in.Tipo)
	entidadTipo := normalizeTipo(in.EntidadTipo)
	idActorPtr := toNullableUUID(in.IDActor)
	idEntidadPtr := toNullableUUID(in.IDEntidad)
	now := time.Now()

	// Deduplicar destinatarios y excluir al propio actor
	seen := make(map[string]struct{}, len(in.Destinatarios))
	notifs := make([]*entity.Notificacion, 0, len(in.Destinatarios))
	userIDs := make([]string, 0, len(in.Destinatarios))
	tokenToUser := make(map[string]string, len(in.Destinatarios))
	tokens := make([]string, 0, len(in.Destinatarios))
	notifByUser := make(map[string]*entity.Notificacion, len(in.Destinatarios))

	for _, d := range in.Destinatarios {
		if d.IDUsuario == "" || d.IDUsuario == in.IDActor {
			continue
		}
		if d.Preferencias != nil && !d.Preferencias.PermiteTipo(tipo) {
			continue
		}
		if _, dup := seen[d.IDUsuario]; dup {
			continue
		}
		seen[d.IDUsuario] = struct{}{}

		n := &entity.Notificacion{
			IDNotificacion: uuid.New().String(),
			IDUsuario:      d.IDUsuario,
			IDActor:        idActorPtr,
			Tipo:           tipo,
			Mensaje:        in.Mensaje,
			EntidadTipo:    entidadTipo,
			IDEntidad:      idEntidadPtr,
			CreadoEn:       now,
		}
		notifs = append(notifs, n)
		userIDs = append(userIDs, d.IDUsuario)
		notifByUser[d.IDUsuario] = n

		if tok := strings.TrimSpace(d.FCMToken); tok != "" {
			if _, existsTok := tokenToUser[tok]; !existsTok {
				tokenToUser[tok] = d.IDUsuario
				tokens = append(tokens, tok)
			}
		}
	}

	if len(notifs) == 0 {
		return nil
	}

	// 1. Inserción masiva en bloques de 200
	if err := uc.repo.CreateBatch(ctx, notifs); err != nil {
		return err
	}

	// 2. WebSocket: solo para usuarios conectados + 1 sola consulta de conteos y 1 sola de actor
	if uc.hub != nil {
		connectedIDs := uc.hub.FilterConnected(userIDs)
		if len(connectedIDs) > 0 {
			var actor entity.Usuario
			if in.IDActor != "" {
				if a, err := uc.usuarioRepo.GetBasicByID(ctx, in.IDActor); err == nil && a != nil {
					actor = *a
				}
			}

			counts, _ := uc.repo.GetUnreadCountsByUsers(ctx, connectedIDs)

			for _, uid := range connectedIDs {
				if n, ok := notifByUser[uid]; ok {
					n.Actor = actor
					uc.hub.NotificarUsuario(uid, ws.NotificacionWSMessage{
						Tipo:    "NOTIFICACION",
						Payload: dto.ToNotificacionDTO(*n),
					})
				}
				if count, ok := counts[uid]; ok {
					uc.hub.NotificarUsuario(uid, ws.NotificacionWSMessage{
						Tipo:    "CONTEO",
						Payload: count,
					})
				}
			}
		}
	}

	// 3. Push FCM en multicast (lotes de 500) + limpieza automática de tokens expirados
	if uc.pushService != nil && len(tokens) > 0 {
		pushMsg := buildPushMessage(tipo, in.Mensaje, entidadTipo, in.IDEntidad)
		go uc.enviarPushMulticast(tokens, tokenToUser, pushMsg)
	}

	return nil
}

func (uc *notificacionUseCase) enviarPushIndividualConToken(idUsuario, fcmToken string, msg domainService.PushMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	invalidToken, err := uc.pushService.EnviarNotificacion(ctx, fcmToken, msg)
	if invalidToken {
		_ = uc.usuarioRepo.UpdateFCMToken(ctx, idUsuario, "")
		return
	}
	if err != nil {
		log.Printf("⚠️ FCM push falló para usuario %s: %v", idUsuario, err)
	}
}

func (uc *notificacionUseCase) enviarPushMulticast(tokens []string, tokenToUser map[string]string, msg domainService.PushMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	invalidTokens, err := uc.pushService.EnviarMulticast(ctx, tokens, msg)
	if err != nil {
		log.Printf("⚠️ FCM multicast con error parcial: %v", err)
	}
	for _, tok := range invalidTokens {
		if uid, ok := tokenToUser[tok]; ok {
			_ = uc.usuarioRepo.UpdateFCMToken(ctx, uid, "")
		}
	}
}

func (uc *notificacionUseCase) ObtenerMisNotificaciones(ctx context.Context, idUsuario string, page, limit int) ([]entity.Notificacion, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		return uc.repo.FindAllByOrganizacion(ctx, activeOrg.IDOrganizacion, limit, offset)
	}
	return uc.repo.FindAllByUser(ctx, idUsuario, limit, offset)
}

func (uc *notificacionUseCase) MarcarComoLeida(ctx context.Context, idNotificacion, idUsuario string) error {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		updated, err := uc.repo.MarkAsReadByOrganizacion(ctx, idNotificacion, activeOrg.IDOrganizacion)
		if err != nil {
			return err
		}
		if !updated {
			return ErrNotificacionNoEncontrada
		}
		uc.emitirConteoNoLeidasOrg(ctx, activeOrg.IDOrganizacion)
		return nil
	}
	updated, err := uc.repo.MarkAsRead(ctx, idNotificacion, idUsuario)
	if err != nil {
		return err
	}
	if !updated {
		return ErrNotificacionNoEncontrada
	}
	uc.emitirConteoNoLeidas(ctx, idUsuario)
	return nil
}

func (uc *notificacionUseCase) MarcarTodasComoLeidas(ctx context.Context, idUsuario string) error {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		if err := uc.repo.MarkAllAsReadByOrganizacion(ctx, activeOrg.IDOrganizacion); err != nil {
			return err
		}
		if uc.hub != nil && uc.hub.IsOrgConnected(activeOrg.IDOrganizacion) {
			uc.hub.NotificarOrganizacion(activeOrg.IDOrganizacion, ws.NotificacionWSMessage{
				Tipo:    "CONTEO",
				Payload: int64(0),
			})
		}
		return nil
	}
	if err := uc.repo.MarkAllAsRead(ctx, idUsuario); err != nil {
		return err
	}
	if uc.hub != nil && uc.hub.IsConnected(idUsuario) {
		uc.hub.NotificarUsuario(idUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: int64(0),
		})
	}
	return nil
}

func (uc *notificacionUseCase) ObtenerConteoNoLeidas(ctx context.Context, idUsuario string) (int64, error) {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		return uc.repo.GetUnreadCountByOrganizacion(ctx, activeOrg.IDOrganizacion)
	}
	return uc.repo.GetUnreadCount(ctx, idUsuario)
}

func (uc *notificacionUseCase) OcultarNotificacion(ctx context.Context, idNotificacion, idUsuario string) error {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		updated, err := uc.repo.SoftDeleteByOrganizacion(ctx, idNotificacion, activeOrg.IDOrganizacion)
		if err != nil {
			return err
		}
		if !updated {
			return ErrNotificacionNoEncontrada
		}
		uc.emitirConteoNoLeidasOrg(ctx, activeOrg.IDOrganizacion)
		return nil
	}
	updated, err := uc.repo.SoftDelete(ctx, idNotificacion, idUsuario)
	if err != nil {
		return err
	}
	if !updated {
		return ErrNotificacionNoEncontrada
	}
	uc.emitirConteoNoLeidas(ctx, idUsuario)
	return nil
}

func (uc *notificacionUseCase) EliminarNotificacion(ctx context.Context, idNotificacion, idUsuario string) error {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		deleted, err := uc.repo.HardDeleteByOrganizacion(ctx, idNotificacion, activeOrg.IDOrganizacion)
		if err != nil {
			return err
		}
		if !deleted {
			return ErrNotificacionNoEncontrada
		}
		uc.emitirConteoNoLeidasOrg(ctx, activeOrg.IDOrganizacion)
		return nil
	}
	deleted, err := uc.repo.HardDelete(ctx, idNotificacion, idUsuario)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrNotificacionNoEncontrada
	}
	uc.emitirConteoNoLeidas(ctx, idUsuario)
	return nil
}

func (uc *notificacionUseCase) OcultarTodasNotificaciones(ctx context.Context, idUsuario string) error {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		if err := uc.repo.SoftDeleteAllByOrganizacion(ctx, activeOrg.IDOrganizacion); err != nil {
			return err
		}
		if uc.hub != nil && uc.hub.IsOrgConnected(activeOrg.IDOrganizacion) {
			uc.hub.NotificarOrganizacion(activeOrg.IDOrganizacion, ws.NotificacionWSMessage{
				Tipo:    "CONTEO",
				Payload: int64(0),
			})
		}
		return nil
	}
	if err := uc.repo.SoftDeleteAll(ctx, idUsuario); err != nil {
		return err
	}
	if uc.hub != nil && uc.hub.IsConnected(idUsuario) {
		uc.hub.NotificarUsuario(idUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: int64(0),
		})
	}
	return nil
}

func (uc *notificacionUseCase) emitirConteoNoLeidas(ctx context.Context, idUsuario string) {
	if uc.hub == nil || !uc.hub.IsConnected(idUsuario) {
		return
	}
	if count, err := uc.repo.GetUnreadCount(ctx, idUsuario); err == nil {
		uc.hub.NotificarUsuario(idUsuario, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
}

func (uc *notificacionUseCase) emitirConteoNoLeidasOrg(ctx context.Context, idOrganizacion string) {
	if uc.hub == nil || !uc.hub.IsOrgConnected(idOrganizacion) {
		return
	}
	if count, err := uc.repo.GetUnreadCountByOrganizacion(ctx, idOrganizacion); err == nil {
		uc.hub.NotificarOrganizacion(idOrganizacion, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
}
