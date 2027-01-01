package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"
	"strings"
	"time"
)

var (
	ErrChatNoEncontrado = errors.New("chat no encontrado")
	ErrChatSinAcceso    = errors.New("no tienes acceso a este chat")
	ErrChatMismoUsuario = errors.New("no puedes iniciar un chat contigo mismo")
	ErrUsuarioBloqueado = errors.New("no es posible enviar mensajes porque existe un bloqueo entre los usuarios")
	ErrMensajeInvalido  = errors.New("el mensaje no es válido")
)

const chatNotifCooldown = 30 * time.Second

// ChatUseCase define las operaciones de negocio para chats.
type ChatUseCase interface {
	ObtenerOCrearChat(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error)
	GetByID(ctx context.Context, idChat, idUsuario string) (*entity.Chat, error)
	GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error)
	EnviarMensaje(ctx context.Context, idChat, idRemitente, contenido, tipo string, idReporteMascota *string) (*entity.Mensaje, error)
	GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error)
	MarcarLeidos(ctx context.Context, idChat, idUsuario string) error
	OcultarChat(ctx context.Context, idChat, idUsuario string) error
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)
}

type chatUseCase struct {
	repo        repository.ChatRepository
	usuarioRepo repository.UsuarioRepository
	notifUC     NotificacionUseCase
}

func NewChatUseCase(repo repository.ChatRepository, usuarioRepo repository.UsuarioRepository, notifUC NotificacionUseCase) ChatUseCase {
	return &chatUseCase{repo: repo, usuarioRepo: usuarioRepo, notifUC: notifUC}
}

func (uc *chatUseCase) ObtenerOCrearChat(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error) {
	if idUsuarioUno == idUsuarioDos {
		return nil, ErrChatMismoUsuario
	}

	if _, err := uc.usuarioRepo.GetBasicByID(ctx, idUsuarioDos); err != nil {
		return nil, errors.New("el usuario no existe")
	}

	if bloqueado, err := uc.repo.ExisteBloqueoEntre(ctx, idUsuarioUno, idUsuarioDos); err == nil && bloqueado {
		return nil, ErrUsuarioBloqueado
	}

	return uc.repo.CrearOObtener(ctx, idUsuarioUno, idUsuarioDos)
}

func (uc *chatUseCase) GetByID(ctx context.Context, idChat, idUsuario string) (*entity.Chat, error) {
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, ErrChatNoEncontrado
	}

	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		user, errU := uc.usuarioRepo.GetForAuth(ctx, idUsuario)
		if errU == nil && user != nil && user.HasPermission("mod_contenido", "leer") {
			return chat, nil
		}
		return nil, ErrChatSinAcceso
	}

	return chat, nil
}

func (uc *chatUseCase) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	return uc.repo.GetMisChats(ctx, idUsuario)
}

func (uc *chatUseCase) EnviarMensaje(ctx context.Context, idChat, idRemitente, contenido, tipo string, idReporteMascota *string) (*entity.Mensaje, error) {
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, ErrChatNoEncontrado
	}

	if chat.IDUsuarioUno != idRemitente && chat.IDUsuarioDos != idRemitente {
		return nil, ErrChatSinAcceso
	}

	idDestinatario := chat.IDUsuarioUno
	if chat.IDUsuarioUno == idRemitente {
		idDestinatario = chat.IDUsuarioDos
	}

	if bloqueado, err := uc.repo.ExisteBloqueoEntre(ctx, idRemitente, idDestinatario); err == nil && bloqueado {
		return nil, ErrUsuarioBloqueado
	}

	tipo = strings.TrimSpace(tipo)
	if tipo == "" {
		tipo = entity.TipoMensajeTexto
	}
	if tipo != entity.TipoMensajeTexto && tipo != entity.TipoMensajeReporte && tipo != entity.TipoMensajeAvistamiento {
		return nil, fmt.Errorf("%w: tipo no soportado", ErrMensajeInvalido)
	}

	if tipo == entity.TipoMensajeReporte || tipo == entity.TipoMensajeAvistamiento {
		if idReporteMascota == nil || strings.TrimSpace(*idReporteMascota) == "" {
			return nil, fmt.Errorf("%w: id_reporte_mascota es requerido", ErrMensajeInvalido)
		}
	}

	contenidoLimpio := strings.TrimSpace(contenido)
	if tipo == entity.TipoMensajeTexto && contenidoLimpio == "" {
		return nil, fmt.Errorf("%w: el mensaje no puede estar vacío", ErrMensajeInvalido)
	}

	m := &entity.Mensaje{
		IDChat:           idChat,
		IDRemitente:      idRemitente,
		Contenido:        contenidoLimpio,
		Tipo:             tipo,
		IDReporteMascota: idReporteMascota,
		Leido:            false,
	}

	if err := uc.repo.CrearMensaje(ctx, m); err != nil {
		return nil, err
	}

	m, err = uc.repo.GetMensajeByID(ctx, m.IDMensaje)
	if err == nil && m != nil {
		go uc.notificarMenciones(idRemitente, contenidoLimpio, entity.NotifEntidadChat, idChat)

		// Si el destinatario ya está dentro de la sala WS del chat, no enviamos notificación/push redundante
		if !ws.GetChatHub().IsUserInChat(idChat, idDestinatario) {
			go func() {
				bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()

				remitente, errUser := uc.usuarioRepo.GetBasicByID(bgCtx, idRemitente)
				nombreRemitente := "Un usuario"
				if errUser == nil && remitente != nil {
					nombreRemitente = remitente.Nombre
				}

				_ = uc.notifUC.CrearNotificacionDeduplicada(bgCtx, CrearNotificacionInput{
					IDUsuario:   idDestinatario,
					IDActor:     idRemitente,
					Tipo:        entity.NotifTipoMensaje,
					Mensaje:     fmt.Sprintf("%s te envió un mensaje", nombreRemitente),
					EntidadTipo: entity.NotifEntidadChat,
					IDEntidad:   idChat,
				}, chatNotifCooldown)
			}()
		}
	}

	return m, err
}

func (uc *chatUseCase) notificarMenciones(idActor, contenido, entidadTipo, idEntidad string) {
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
		Mensaje:       "te mencionó en un mensaje",
		EntidadTipo:   entidadTipo,
		IDEntidad:     idEntidad,
	})
}

func (uc *chatUseCase) GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error) {
	if _, err := uc.GetByID(ctx, idChat, idUsuario); err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 30
	} else if limit > 100 {
		limit = 100
	}

	return uc.repo.GetMensajes(ctx, idChat, idUsuario, limit, offset)
}

func (uc *chatUseCase) MarcarLeidos(ctx context.Context, idChat, idUsuario string) error {
	chat, err := uc.GetByID(ctx, idChat, idUsuario)
	if err != nil {
		return err
	}
	// Solo los participantes reales marcan mensajes como leídos (evita que un moderador altere el estado)
	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		return nil
	}
	return uc.repo.MarcarLeidos(ctx, idChat, idUsuario)
}

func (uc *chatUseCase) OcultarChat(ctx context.Context, idChat, idUsuario string) error {
	chat, err := uc.GetByID(ctx, idChat, idUsuario)
	if err != nil {
		return err
	}
	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		return ErrChatSinAcceso
	}
	return uc.repo.OcultarChat(ctx, idChat, idUsuario)
}

func (uc *chatUseCase) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	return uc.repo.GetUnreadCount(ctx, idUsuario)
}
