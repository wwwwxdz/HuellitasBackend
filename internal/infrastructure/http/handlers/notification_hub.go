package handlers

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// NotificacionWSMessage es el sobre que viaja por el WebSocket.
type NotificacionWSMessage struct {
	Tipo    string      `json:"tipo"` // "NOTIFICACION" | "CONTEO" | "PING"
	Payload interface{} `json:"payload"`
}

type notifClient struct {
	idUsuario string
	conn      *websocket.Conn
	send      chan []byte
}

// NotificationHub gestiona las conexiones WebSocket globales por usuario.
type NotificationHub struct {
	mu      sync.RWMutex
	clients map[string]map[*notifClient]struct{} // idUsuario -> set de conexiones
}

var notifHubInstance *NotificationHub
var notifHubOnce sync.Once

// GetNotificationHub devuelve el singleton del hub de notificaciones.
func GetNotificationHub() *NotificationHub {
	notifHubOnce.Do(func() {
		notifHubInstance = &NotificationHub{
			clients: make(map[string]map[*notifClient]struct{}),
		}
	})
	return notifHubInstance
}

func (h *NotificationHub) Register(c *notifClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.idUsuario] == nil {
		h.clients[c.idUsuario] = make(map[*notifClient]struct{})
	}
	h.clients[c.idUsuario][c] = struct{}{}
	log.Printf("[NOTIF-WS] Usuario conectado: %s (Conexiones: %d)", c.idUsuario, len(h.clients[c.idUsuario]))
}

func (h *NotificationHub) Unregister(c *notifClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[c.idUsuario]; ok {
		delete(conns, c)
		if len(conns) == 0 {
			delete(h.clients, c.idUsuario)
		}
	}
	close(c.send)
}

// NotificarUsuario envía una notificación a todas las conexiones activas de un usuario.
func (h *NotificationHub) NotificarUsuario(idUsuario string, msg NotificacionWSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	if conns, ok := h.clients[idUsuario]; ok {
		for c := range conns {
			select {
			case c.send <- data:
			default:
				// Cliente lento, se descarta para esta conexión
			}
		}
	}
}

func (c *notifClient) WritePump() {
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

func (c *notifClient) ReadPump(hub *NotificationHub) {
	defer func() {
		hub.Unregister(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		// El cliente no necesita enviar nada por aquí por ahora, 
		// solo mantenemos la conexión abierta.
	}
}
