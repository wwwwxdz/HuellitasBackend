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

// ChatUseCase define las operaciones de negocio para chats personales y de organización.
type ChatUseCase interface {
	ObtenerOCrearChat(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error)
	ObtenerOCrearChatConOrganizacion(ctx context.Context, idCiudadano, idOrganizacion string) (*entity.Chat, error)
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
	orgRepo     repository.OrganizacionRepository
	notifUC     NotificacionUseCase
}

func NewChatUseCase(
	repo repository.ChatRepository,
	usuarioRepo repository.UsuarioRepository,
	orgRepo repository.OrganizacionRepository,
	notifUC NotificacionUseCase,
) ChatUseCase {
	return &chatUseCase{repo: repo, usuarioRepo: usuarioRepo, orgRepo: orgRepo, notifUC: notifUC}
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

func (uc *chatUseCase) ObtenerOCrearChatConOrganizacion(ctx context.Context, idCiudadano, idOrganizacion string) (*entity.Chat, error) {
	if uc.orgRepo == nil {
		return nil, errors.New("organizaciones no disponibles")
	}
	org, err := uc.orgRepo.GetByID(ctx, idOrganizacion)
	if err != nil || org == nil || org.Estado != entity.OrgEstadoAprobado {
		return nil, errors.New("la organización no existe o no está aprobada")
	}
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil && activeOrg.IDOrganizacion == org.IDOrganizacion {
		return nil, ErrChatMismoUsuario
	}
	if memberOrg, errMember := uc.orgRepo.GetApprovedForMember(ctx, org.IDOrganizacion, idCiudadano); errMember == nil && memberOrg != nil {
		return nil, ErrChatMismoUsuario
	}

	return uc.repo.CrearOObtenerConOrganizacion(ctx, idCiudadano, org.IDOrganizacion, org.IDUsuarioCreador)
}

func (uc *chatUseCase) isActingAsChatOrg(ctx context.Context, chat *entity.Chat) *entity.Organizacion {
	if chat == nil || chat.IDOrganizacion == nil || *chat.IDOrganizacion == "" {
		return nil
	}
	activeOrg := entity.ActiveOrganizacionFromContext(ctx)
	if activeOrg != nil && activeOrg.IDOrganizacion == *chat.IDOrganizacion {
		return activeOrg
	}
	return nil
}

func (uc *chatUseCase) GetByID(ctx context.Context, idChat, idUsuario string) (*entity.Chat, error) {
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, ErrChatNoEncontrado
	}

	// Chat de organización: permitido para el ciudadano (IDUsuarioUno) o cualquier miembro aprobado de esa org
	if chat.IDOrganizacion != nil && *chat.IDOrganizacion != "" {
		if uc.isActingAsChatOrg(ctx, chat) != nil || chat.IDUsuarioUno == idUsuario {
			return chat, nil
		}
		if uc.orgRepo != nil {
			if org, errOrg := uc.orgRepo.GetApprovedForMember(ctx, *chat.IDOrganizacion, idUsuario); errOrg == nil && org != nil {
				return chat, nil
			}
		}
	} else if chat.IDUsuarioUno == idUsuario || chat.IDUsuarioDos == idUsuario {
		return chat, nil
	}

	user, errU := uc.usuarioRepo.GetForAuth(ctx, idUsuario)
	if errU == nil && user != nil && user.HasPermission("mod_contenido", "leer") {
		return chat, nil
	}
	return nil, ErrChatSinAcceso
}

func (uc *chatUseCase) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		return uc.repo.GetChatsByOrganizacion(ctx, activeOrg.IDOrganizacion)
	}
	return uc.repo.GetMisChats(ctx, idUsuario)
}

func (uc *chatUseCase) EnviarMensaje(ctx context.Context, idChat, idRemitente, contenido, tipo string, idReporteMascota *string) (*entity.Mensaje, error) {
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, ErrChatNoEncontrado
	}

	actingOrg := uc.isActingAsChatOrg(ctx, chat)
	isOrgChat := chat.IDOrganizacion != nil && *chat.IDOrganizacion != ""

	if isOrgChat {
		if actingOrg == nil && chat.IDUsuarioUno != idRemitente {
			return nil, ErrChatSinAcceso
		}
	} else {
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
	if actingOrg != nil {
		orgID := actingOrg.IDOrganizacion
		m.IDOrganizacionRemitente = &orgID
	}

	if err := uc.repo.CrearMensaje(ctx, m); err != nil {
		return nil, err
	}

	m, err = uc.repo.GetMensajeByID(ctx, m.IDMensaje)
	if err == nil && m != nil {
		go uc.notificarMenciones(idRemitente, contenidoLimpio, entity.NotifEntidadChat, idChat)

		if isOrgChat {
			if actingOrg != nil {
				// La organización responde al ciudadano -> notificar al ciudadano si no está en la sala WS
				if !ws.GetChatHub().IsUserInChat(idChat, chat.IDUsuarioUno) {
					orgNombre := actingOrg.Nombre
					citizenID := chat.IDUsuarioUno
					go func() {
						bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
						defer cancel()
						_ = uc.notifUC.CrearNotificacionDeduplicada(bgCtx, CrearNotificacionInput{
							IDUsuario:   citizenID,
							IDActor:     "",
							Tipo:        entity.NotifTipoMensaje,
							Mensaje:     fmt.Sprintf("%s te envió un mensaje", orgNombre),
							EntidadTipo: entity.NotifEntidadChat,
							IDEntidad:   idChat,
						}, chatNotifCooldown)
					}()
				}
			} else {
				// El ciudadano escribe a la organización -> notificar a la bandeja de la organización
				orgID := *chat.IDOrganizacion
				if !ws.GetChatHub().IsOrgInChat(idChat, orgID) {
					fallbackUserID := chat.IDUsuarioDos
					go func() {
						bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
						defer cancel()
						remitente, errUser := uc.usuarioRepo.GetBasicByID(bgCtx, idRemitente)
						nombreRemitente := "Un usuario"
						if errUser == nil && remitente != nil {
							nombreRemitente = remitente.Nombre
						}
						_ = uc.notifUC.CrearNotificacionDeduplicada(bgCtx, CrearNotificacionInput{
							IDUsuario:      fallbackUserID,
							IDOrganizacion: orgID,
							IDActor:        idRemitente,
							Tipo:           entity.NotifTipoMensaje,
							Mensaje:        fmt.Sprintf("%s envió un mensaje", nombreRemitente),
							EntidadTipo:    entity.NotifEntidadChat,
							IDEntidad:      idChat,
						}, chatNotifCooldown)
					}()
				}
			}
		} else {
			idDestinatario := chat.IDUsuarioUno
			if chat.IDUsuarioUno == idRemitente {
				idDestinatario = chat.IDUsuarioDos
			}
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
	if chat.IDOrganizacion != nil && *chat.IDOrganizacion != "" {
		if uc.isActingAsChatOrg(ctx, chat) != nil {
			return uc.repo.MarcarLeidosComoOrganizacion(ctx, idChat)
		}
		if chat.IDUsuarioUno == idUsuario {
			return uc.repo.MarcarLeidos(ctx, idChat, idUsuario, true)
		}
		return nil
	}
	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		return nil
	}
	return uc.repo.MarcarLeidos(ctx, idChat, idUsuario, false)
}

func (uc *chatUseCase) OcultarChat(ctx context.Context, idChat, idUsuario string) error {
	chat, err := uc.GetByID(ctx, idChat, idUsuario)
	if err != nil {
		return err
	}
	if chat.IDOrganizacion != nil && *chat.IDOrganizacion != "" {
		if uc.isActingAsChatOrg(ctx, chat) != nil {
			return uc.repo.OcultarChatPorOrganizacion(ctx, idChat)
		}
		if chat.IDUsuarioUno == idUsuario {
			return uc.repo.OcultarChat(ctx, idChat, idUsuario)
		}
		return ErrChatSinAcceso
	}
	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		return ErrChatSinAcceso
	}
	return uc.repo.OcultarChat(ctx, idChat, idUsuario)
}

func (uc *chatUseCase) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	if activeOrg := entity.ActiveOrganizacionFromContext(ctx); activeOrg != nil {
		return uc.repo.GetUnreadCountByOrganizacion(ctx, activeOrg.IDOrganizacion)
	}
	return uc.repo.GetUnreadCount(ctx, idUsuario)
}
