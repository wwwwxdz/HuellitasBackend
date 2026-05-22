package ws

import (
	"encoding/json"
	"mascotas/internal/domain/repository"
	"sync"
	"time"
	"context"

	"github.com/gorilla/websocket"
)

// WSMessage es el sobre que viaja por el WebSocket.
type WSMessage struct {
	Tipo    string          `json:"tipo"` // "mensaje" | "leido" | "error" | "ping"
	IDChat  string          `json:"id_chat"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Client representa una conexión WebSocket activa de un usuario en un chat.
type Client struct {
	IDUsuario string
	IDChat    string
	Conn      *websocket.Conn
	Send      chan []byte
}

// ChatHub gestiona todas las conexiones WebSocket activas agrupadas por id_chat.
type ChatHub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
	repo  repository.UsuarioRepository
}

var hubInstance *ChatHub
var hubOnce sync.Once

// GetChatHub devuelve el singleton del hub.
func GetChatHub() *ChatHub {
	hubOnce.Do(func() {
		hubInstance = &ChatHub{
			rooms: make(map[string]map[*Client]struct{}),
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
	repo := h.repo
	h.mu.Unlock()

	if repo != nil {
		_ = repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
	}
}

func (h *ChatHub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[c.IDChat]; ok {
		delete(room, c)
		if len(room) == 0 {
			delete(h.rooms, c.IDChat)
		}
	}
	close(c.Send)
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

func (c *Client) ReadPump(hub *ChatHub, onMessage func(idChat, idUsuario, contenido string), onLeido func(idChat, idUsuario string)) {
	defer func() {
		hub.Unregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(4096)
	_ = c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		_ = c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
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
				Contenido string `json:"contenido"`
			}
			if err := json.Unmarshal(msg.Payload, &body); err != nil || body.Contenido == "" {
				continue
			}
			onMessage(c.IDChat, c.IDUsuario, body.Contenido)

		case "leido":
			onLeido(c.IDChat, c.IDUsuario)
		}
	}
}
