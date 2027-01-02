package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// ChatRepository define las operaciones de persistencia para chats y mensajes.
type ChatRepository interface {
	// --- Chats ---

	// CrearOObtener devuelve el chat personal existente entre dos usuarios o lo crea si no existe.
	CrearOObtener(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error)

	// CrearOObtenerConOrganizacion devuelve el chat existente entre un ciudadano y una organización o lo crea.
	CrearOObtenerConOrganizacion(ctx context.Context, idCiudadano, idOrganizacion, idCreadorOrg string) (*entity.Chat, error)

	// GetByID devuelve un chat por su ID con sus participantes y organización (si aplica).
	GetByID(ctx context.Context, idChat string) (*entity.Chat, error)

	// GetMisChats devuelve los chats personales y chats ciudadano->organización del usuario.
	GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error)

	// GetChatsByOrganizacion devuelve todos los chats visibles de la bandeja compartida de una organización.
	GetChatsByOrganizacion(ctx context.Context, idOrganizacion string) ([]entity.Chat, error)

	// --- Mensajes ---

	// CrearMensaje guarda un nuevo mensaje en la BD y reactiva la visibilidad del chat.
	CrearMensaje(ctx context.Context, m *entity.Mensaje) error

	// GetMensajes devuelve los mensajes de un chat paginados (más recientes primero, invertidos a cronológico).
	GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error)

	// GetMensajeByID devuelve un mensaje específico por su ID con sus relaciones pre-cargadas.
	GetMensajeByID(ctx context.Context, idMensaje string) (*entity.Mensaje, error)

	// MarcarLeidos marca como leídos los mensajes entrantes en un chat personal o como ciudadano en un chat de organización.
	MarcarLeidos(ctx context.Context, idChat, idUsuario string, isOrgChat bool) error

	// MarcarLeidosComoOrganizacion marca como leídos los mensajes enviados por el ciudadano en un chat de organización.
	MarcarLeidosComoOrganizacion(ctx context.Context, idChat string) error

	// OcultarChat marca el chat como oculto para un usuario en específico.
	OcultarChat(ctx context.Context, idChat, idUsuario string) error

	// OcultarChatPorOrganizacion marca el chat como oculto en la bandeja de la organización.
	OcultarChatPorOrganizacion(ctx context.Context, idChat string) error

	// MostrarChat marca el chat como visible para todos los participantes.
	MostrarChat(ctx context.Context, idChat string) error

	// ExisteBloqueoEntre indica si alguno de los dos usuarios bloqueó al otro.
	ExisteBloqueoEntre(ctx context.Context, idUno, idDos string) (bool, error)

	// GetUnreadCount devuelve el total global de mensajes sin leer del usuario en sus chats visibles.
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)

	// GetUnreadCountByOrganizacion devuelve el total de mensajes sin leer en la bandeja de la organización.
	GetUnreadCountByOrganizacion(ctx context.Context, idOrganizacion string) (int64, error)
}
