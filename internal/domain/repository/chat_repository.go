package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// ChatRepository define las operaciones de persistencia para chats y mensajes.
type ChatRepository interface {
	// --- Chats ---

	// CrearOObtener devuelve el chat existente entre dos usuarios o lo crea si no existe.
	CrearOObtener(ctx context.Context, idUsuarioUno, idUsuarioDos string) (*entity.Chat, error)

	// GetByID devuelve un chat por su ID con sus participantes.
	GetByID(ctx context.Context, idChat string) (*entity.Chat, error)

	// GetMisChats devuelve todos los chats de un usuario con el último mensaje de cada uno.
	GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error)

	// --- Mensajes ---

	// CrearMensaje guarda un nuevo mensaje en la BD.
	CrearMensaje(ctx context.Context, m *entity.Mensaje) error

	// GetMensajes devuelve los mensajes de un chat paginados (más recientes primero).
	GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error)

	// GetMensajeByID devuelve un mensaje específico por su ID con sus relaciones pre-cargadas.
	GetMensajeByID(ctx context.Context, idMensaje string) (*entity.Mensaje, error)

	// MarcarLeidos marca como leídos todos los mensajes de un chat que no fueron enviados por idUsuario.
	MarcarLeidos(ctx context.Context, idChat, idUsuario string) error

	// OcultarChat marca el chat como oculto para un usuario en específico.
	OcultarChat(ctx context.Context, idChat, idUsuario string) error

	// MostrarChat marca el chat como visible para ambos usuarios (usado cuando hay un nuevo mensaje).
	MostrarChat(ctx context.Context, idChat string) error

	// ExisteBloqueoEntre indica si alguno de los dos usuarios bloqueó al otro.
	ExisteBloqueoEntre(ctx context.Context, idUno, idDos string) (bool, error)

	// GetUnreadCount devuelve el total global de mensajes sin leer del usuario en sus chats visibles.
	GetUnreadCount(ctx context.Context, idUsuario string) (int64, error)
}
