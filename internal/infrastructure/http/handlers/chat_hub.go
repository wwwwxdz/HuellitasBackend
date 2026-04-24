package handlers

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WSMessage es el sobre que viaja por el WebSocket.
type WSMessage struct {
	Tipo      string          `json:"tipo"`       // "mensaje" | "leido" | "error" | "ping"
	IDChat    string          `json:"id_chat"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// client representa una conexión WebSocket activa de un usuario en un chat.
type client struct {
	idUsuario string
	idChat    string
	conn      *websocket.Conn
	send      chan []byte
}

// ChatHub gestiona todas las conexiones WebSocket activas agrupadas por id_chat.
// Es un singleton que se comparte entre todos los handlers.
type ChatHub struct {
	mu      sync.RWMutex
	// rooms: idChat → set de clients
	rooms   map[string]map[*client]struct{}
}

var hubInstance *ChatHub
var hubOnce sync.Once

// GetChatHub devuelve el singleton del hub.
func GetChatHub() *ChatHub {
	hubOnce.Do(func() {
		hubInstance = &ChatHub{
			rooms: make(map[string]map[*client]struct{}),
		}
	})
	return hubInstance
}

// register agrega un cliente a la sala de su chat.
func (h *ChatHub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[c.idChat] == nil {
		h.rooms[c.idChat] = make(map[*client]struct{})
	}
	h.rooms[c.idChat][c] = struct{}{}
}

// unregister elimina un cliente y cierra su canal.
func (h *ChatHub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[c.idChat]; ok {
		delete(room, c)
		if len(room) == 0 {
			delete(h.rooms, c.idChat)
		}
	}
	close(c.send)
}

// Broadcast envía un mensaje a todos los clientes de un chat excepto al remitente.
func (h *ChatHub) Broadcast(idChat string, msg WSMessage, exceptoIDUsuario string) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		if c.idUsuario == exceptoIDUsuario {
			continue
		}
		select {
		case c.send <- data:
		default:
			// Canal lleno: cliente lento, se descarta
		}
	}
}

// BroadcastAll envía a todos los clientes del chat incluyendo al remitente.
func (h *ChatHub) BroadcastAll(idChat string, msg WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for c := range h.rooms[idChat] {
		select {
		case c.send <- data:
		default:
		}
	}
}

// writePump escribe mensajes del canal send a la conexión WebSocket.
func writePump(c *client) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump lee mensajes entrantes del WebSocket.
// El cliente solo puede enviar mensajes de tipo "mensaje" y "leido".
func readPump(c *client, hub *ChatHub, onMessage func(idChat, idUsuario, contenido string), onLeido func(idChat, idUsuario string)) {
	defer func() {
		hub.unregister(c)
		c.conn.Close()
		log.Printf("[WS] cliente desconectado: usuario=%s chat=%s", c.idUsuario, c.idChat)
	}()

	c.conn.SetReadLimit(4096)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[WS] error lectura: %v", err)
			}
			break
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
			onMessage(c.idChat, c.idUsuario, body.Contenido)

		case "leido":
			onLeido(c.idChat, c.idUsuario)

		case "ping":
			// keepalive del cliente, ignorar
		}
	}
}
