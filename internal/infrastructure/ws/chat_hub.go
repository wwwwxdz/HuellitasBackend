package ws

import (
	"context"
	"encoding/json"
	"mascotas/internal/domain/repository"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSMessage es el sobre que viaja por el WebSocket.
type WSMessage struct {
	Tipo    string          `json:"tipo"` // "mensaje" | "leido" | "error" | "ping" | "connected"
	IDChat  string          `json:"id_chat"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Client representa una conexión WebSocket activa de un usuario (o miembro en modo organización) en un chat.
type Client struct {
	IDUsuario      string
	IDOrganizacion string
	IDChat         string
	Conn           *websocket.Conn
	Send           chan []byte
	closeOnce      sync.Once
}

func (c *Client) closeSend() {
	c.closeOnce.Do(func() {
		close(c.Send)
	})
}

// ChatHub gestiona todas las conexiones WebSocket activas agrupadas por id_chat.
type ChatHub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
	users map[string]map[*Client]struct{} // índice por id_usuario para consultas O(1) de presencia
	repo  repository.UsuarioRepository
}

var hubInstance *ChatHub
var hubOnce sync.Once

// GetChatHub devuelve el singleton del hub.
func GetChatHub() *ChatHub {
	hubOnce.Do(func() {
		hubInstance = &ChatHub{
			rooms: make(map[string]map[*Client]struct{}),
			users: make(map[string]map[*Client]struct{}),
		}
	})
	return hubInstance
}

func (h *ChatHub) SetRepository(repo repository.UsuarioRepository) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.repo = repo
}

func (h *ChatHub) Register(c *Client) {
	h.mu.Lock()
	if h.rooms[c.IDChat] == nil {
		h.rooms[c.IDChat] = make(map[*Client]struct{})
	}
	h.rooms[c.IDChat][c] = struct{}{}

	if h.users[c.IDUsuario] == nil {
		h.users[c.IDUsuario] = make(map[*Client]struct{})
	}
	h.users[c.IDUsuario][c] = struct{}{}

	repo := h.repo
	h.mu.Unlock()

	if repo != nil {
		uid := c.IDUsuario
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = repo.UpdateUltimoPing(ctx, uid)
		}()
	}
}

func (h *ChatHub) Unregister(c *Client) {
	h.mu.Lock()
	if room, ok := h.rooms[c.IDChat]; ok {
		delete(room, c)
		if len(room) == 0 {
			delete(h.rooms, c.IDChat)
		}
	}

	isLastChatConn := false
	if userConns, ok := h.users[c.IDUsuario]; ok {
		delete(userConns, c)
		if len(userConns) == 0 {
			delete(h.users, c.IDUsuario)
			isLastChatConn = true
		}
	}
	c.closeSend()
	repo := h.repo
	h.mu.Unlock()

	// Solo marcar offline si tampoco tiene sesiones activas en NotificationHub
	if isLastChatConn && repo != nil && !GetNotificationHub().IsConnected(c.IDUsuario) {
		uid := c.IDUsuario
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = repo.ClearUltimoPing(ctx, uid)
		}()
	}
}

// DisconnectUser cierra todas las conexiones WebSocket de chat de un usuario (ej. al hacer logout o baneo).
func (h *ChatHub) DisconnectUser(idUsuario string) {
	h.mu.Lock()
	userConns := h.users[idUsuario]
	delete(h.users, idUsuario)
	for c := range userConns {
		if room, ok := h.rooms[c.IDChat]; ok {
			delete(room, c)
			if len(room) == 0 {
				delete(h.rooms, c.IDChat)
			}
		}
		c.closeSend()
	}
	h.mu.Unlock()

	for c := range userConns {
		_ = c.Conn.Close()
	}
}

// IsUserConnected indica si el usuario tiene al menos una conexión activa en cualquier chat.
func (h *ChatHub) IsUserConnected(idUsuario string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users[idUsuario]) > 0
}

// IsUserInChat indica si el usuario tiene una conexión WebSocket activa dentro de la sala del chat.
func (h *ChatHub) IsUserInChat(idChat, idUsuario string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		if c.IDUsuario == idUsuario && c.IDOrganizacion == "" {
			return true
		}
	}
	return false
}

// IsOrgInChat indica si al menos un miembro de la organización está conectado dentro de la sala del chat.
func (h *ChatHub) IsOrgInChat(idChat, idOrganizacion string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		if c.IDOrganizacion == idOrganizacion {
			return true
		}
	}
	return false
}

// SendToClient envía un mensaje de forma segura a una conexión puntual (verificando registro bajo RLock).
func (h *ChatHub) SendToClient(c *Client, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if room, ok := h.rooms[c.IDChat]; ok {
		if _, registered := room[c]; registered {
			select {
			case c.Send <- data:
			default:
			}
		}
	}
}

func (h *ChatHub) Broadcast(idChat string, msg WSMessage, exceptoIDUsuario string) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		if c.IDUsuario == exceptoIDUsuario {
			continue
		}
		select {
		case c.Send <- data:
		default:
		}
	}
}

func (h *ChatHub) BroadcastAll(idChat string, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		select {
		case c.Send <- data:
		default:
		}
	}
}

func (h *ChatHub) SendToUser(idChat string, msg WSMessage, idUsuario string) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		if c.IDUsuario == idUsuario {
			select {
			case c.Send <- data:
			default:
			}
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Send:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) ReadPump(
	hub *ChatHub,
	onMessage func(idChat, idUsuario, contenido, tipo string, idReporte *string),
	onLeido func(idChat, idUsuario string),
) {
	defer func() {
		hub.Unregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(4096)
	_ = c.Conn.SetReadDeadline(time.Now().Add(75 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		_ = c.Conn.SetReadDeadline(time.Now().Add(75 * time.Second))
		if hub.repo != nil {
			_ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
		}
		return nil
	})

	for {
		_, raw, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		_ = c.Conn.SetReadDeadline(time.Now().Add(75 * time.Second))
		if hub.repo != nil {
			_ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
		}

		var msg WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Tipo {
		case "mensaje":
			var body struct {
				Contenido        string  `json:"contenido"`
				Tipo             string  `json:"tipo"`
				IDReporteMascota *string `json:"id_reporte_mascota"`
			}
			if err := json.Unmarshal(msg.Payload, &body); err != nil {
				continue
			}
			contenido := strings.TrimSpace(body.Contenido)
			tipo := strings.TrimSpace(body.Tipo)
			if tipo == "" {
				tipo = "texto"
			}
			if tipo == "texto" && contenido == "" {
				continue
			}
			onMessage(c.IDChat, c.IDUsuario, contenido, tipo, body.IDReporteMascota)

		case "leido":
			onLeido(c.IDChat, c.IDUsuario)
		}
	}
}
