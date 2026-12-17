package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"
)

// ChatUseCase define las operaciones de negocio para chats.
type ChatUseCase interface {
	// ObtenerOCrearChat devuelve el chat entre dos usuarios, creándolo si no existe.
	ObtenerOCrearChat(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error)

	// GetByID devuelve un chat por ID, validando que el usuario sea participante.
	GetByID(ctx context.Context, idChat, idUsuario string) (*entity.Chat, error)

	// GetMisChats devuelve todos los chats del usuario autenticado.
	GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error)

	// EnviarMensaje guarda un mensaje y lo devuelve con el remitente cargado.
	EnviarMensaje(ctx context.Context, idChat, idRemitente, contenido, tipo string, idReporteMascota *string) (*entity.Mensaje, error)

	// GetMensajes devuelve el historial paginado de un chat.
	GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error)

	// MarcarLeidos marca como leídos los mensajes del otro usuario en el chat.
	MarcarLeidos(ctx context.Context, idChat, idUsuario string) error

	// GetUnreadCount devuelve el total de mensajes no leídos para el usuario autenticado.
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)

	// OcultarChat oculta un chat para el usuario especificado.
	OcultarChat(ctx context.Context, idChat, idUsuario string) error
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
		return nil, errors.New("no puedes iniciar un chat contigo mismo")
	}

	// Verificar que el otro usuario existe
	if _, err := uc.usuarioRepo.GetByID(ctx, idUsuarioDos); err != nil {
		return nil, errors.New("el usuario no existe")
	}

	return uc.repo.CrearOObtener(ctx, idUsuarioUno, idUsuarioDos)
}

func (uc *chatUseCase) GetByID(ctx context.Context, idChat, idUsuario string) (*entity.Chat, error) {
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, errors.New("chat no encontrado")
	}

	if chat.IDUsuarioUno != idUsuario && chat.IDUsuarioDos != idUsuario {
		// Permitir acceso si el usuario es moderador o admin con permisos de mod_contenido
		user, errU := uc.usuarioRepo.GetByID(ctx, idUsuario)
		if errU == nil && user != nil && user.HasPermission("mod_contenido", "leer") {
			return chat, nil
		}
		return nil, errors.New("no tienes acceso a este chat")
	}

	return chat, nil
}

func (uc *chatUseCase) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	return uc.repo.GetMisChats(ctx, idUsuario)
}

func (uc *chatUseCase) EnviarMensaje(ctx context.Context, idChat, idRemitente, contenido, tipo string, idReporteMascota *string) (*entity.Mensaje, error) {
	// Verificar que el remitente pertenece al chat
	chat, err := uc.repo.GetByID(ctx, idChat)
	if err != nil {
		return nil, errors.New("chat no encontrado")
	}

	if chat.IDUsuarioUno != idRemitente && chat.IDUsuarioDos != idRemitente {
		return nil, errors.New("no tienes acceso a este chat")
	}

	// Validar tipo
	if tipo == "" {
		tipo = entity.TipoMensajeTexto
	}
	if tipo != entity.TipoMensajeTexto && tipo != entity.TipoMensajeReporte && tipo != entity.TipoMensajeAvistamiento {
		return nil, errors.New("tipo de mensaje no válido")
	}

	// Si es tipo reporte o avistamiento, validar que se proporcione el ID
	if tipo == entity.TipoMensajeReporte || tipo == entity.TipoMensajeAvistamiento {
		if idReporteMascota == nil || *idReporteMascota == "" {
			return nil, errors.New("id_reporte_mascota es requerido para mensajes de tipo reporte o avistamiento")
		}
	}

	// Si es texto, validar que no esté vacío
	if tipo == entity.TipoMensajeTexto && contenido == "" {
		return nil, errors.New("el mensaje no puede estar vacío")
	}

	m := &entity.Mensaje{
		IDChat:           idChat,
		IDRemitente:      idRemitente,
		Contenido:        contenido,
		Tipo:             tipo,
		IDReporteMascota: idReporteMascota,
		Leido:            false,
	}

	if err := uc.repo.CrearMensaje(ctx, m); err != nil {
		return nil, err
	}

	// Recargar con remitente y reporte (si aplica) para la respuesta / broadcast WS
	m, err = uc.repo.GetMensajeByID(ctx, m.IDMensaje)
	if err == nil && m != nil {
		// --- Menciones ---
		go uc.notificarMenciones(ctx, idRemitente, contenido, "CHAT", idChat)

		// Notificar al destinatario del mensaje
		var idDestinatario string
		if chat.IDUsuarioUno == idRemitente {
			idDestinatario = chat.IDUsuarioDos
		} else {
			idDestinatario = chat.IDUsuarioUno
		}

		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			remitente, errUser := uc.usuarioRepo.GetByID(bgCtx, idRemitente)
			nombreRemitente := "Un usuario"
			if errUser == nil && remitente != nil {
				nombreRemitente = remitente.Nombre
			}

			_ = uc.notifUC.CrearNotificacion(bgCtx, CrearNotificacionInput{
				IDUsuario:   idDestinatario,
				IDActor:     idRemitente,
				Tipo:        "MENSAJE",
				Mensaje:     fmt.Sprintf("%s te envió un mensaje", nombreRemitente),
				EntidadTipo: "CHAT",
				IDEntidad:   idChat,
			})
		}()
	}

	return m, err
}

func (uc *chatUseCase) notificarMenciones(_ context.Context, idActor, contenido, entidadTipo, idEntidad string) {
	nombres := ExtraerMenciones(contenido)
	if len(nombres) == 0 {
		return
	}

	// Crear contexto propio para evitar cancelaciones del request principal
	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usuarios, err := uc.usuarioRepo.GetByNames(bgCtx, nombres)
	if err != nil {
		return
	}

	for _, u := range usuarios {
		if u.IDUsuario == idActor {
			continue
		}
		_ = uc.notifUC.CrearNotificacion(bgCtx, CrearNotificacionInput{
			IDUsuario:   u.IDUsuario,
			IDActor:     idActor,
			Tipo:        "MENCION",
			Mensaje:     "te mencionó en un mensaje",
			EntidadTipo: entidadTipo,
			IDEntidad:   idEntidad,
		})
	}
}

func (uc *chatUseCase) GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error) {
	// Verificar acceso
	if _, err := uc.GetByID(ctx, idChat, idUsuario); err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 30
	}

	return uc.repo.GetMensajes(ctx, idChat, idUsuario, limit, offset)
}

func (uc *chatUseCase) MarcarLeidos(ctx context.Context, idChat, idUsuario string) error {
	// Verificar acceso
	if _, err := uc.GetByID(ctx, idChat, idUsuario); err != nil {
		return err
	}
	return uc.repo.MarcarLeidos(ctx, idChat, idUsuario)
}

func (uc *chatUseCase) OcultarChat(ctx context.Context, idChat, idUsuario string) error {
	// Verificar que el usuario pertenece al chat
	if _, err := uc.GetByID(ctx, idChat, idUsuario); err != nil {
		return err
	}
	return uc.repo.OcultarChat(ctx, idChat, idUsuario)
}

func (uc *chatUseCase) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	return uc.repo.CountUnreadMensajes(ctx, idUsuario)
}

