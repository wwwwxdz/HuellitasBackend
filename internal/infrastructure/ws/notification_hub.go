package ws

import (
	"context"
	"encoding/json"
	"mascotas/internal/domain/repository"
	"sync"
	"time"

	"net/http"

	"github.com/gorilla/websocket"
)

// Upgrader es la configuración compartida para mejorar conexiones HTTP a WebSocket.
var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // En producción, restringir a dominios permitidos
	},
}

// NotificacionWSMessage es el sobre que viaja por el WebSocket.
type NotificacionWSMessage struct {
	Tipo    string      `json:"tipo"` // "NOTIFICACION" | "CONTEO" | "PING"
	Payload interface{} `json:"payload"`
}

type NotifClient struct {
	IDUsuario string
	Conn      *websocket.Conn
	Send      chan []byte
}

// NotificationHub gestiona las conexiones WebSocket globales por usuario.
type NotificationHub struct {
	mu      sync.RWMutex
	clients map[string]map[*NotifClient]struct{} // idUsuario -> set de conexiones
	repo    repository.UsuarioRepository
}

var notifHubInstance *NotificationHub
var notifHubOnce sync.Once

// GetNotificationHub devuelve el singleton del hub de notificaciones.
func GetNotificationHub() *NotificationHub {
	notifHubOnce.Do(func() {
		notifHubInstance = &NotificationHub{
			clients: make(map[string]map[*NotifClient]struct{}),
		}
	})
	return notifHubInstance
}

func (h *NotificationHub) SetRepository(repo repository.UsuarioRepository) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.repo = repo
}

func (h *NotificationHub) Register(c *NotifClient) {
	h.mu.Lock()
	if h.clients[c.IDUsuario] == nil {
		h.clients[c.IDUsuario] = make(map[*NotifClient]struct{})
	}
	h.clients[c.IDUsuario][c] = struct{}{}
	repo := h.repo
	h.mu.Unlock()

	// Marcar como online en la DB si es la primera conexión
	if repo != nil {
		_ = repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
	}
}

func (h *NotificationHub) Unregister(c *NotifClient) {
	h.mu.Lock()
	isLast := false
	if conns, ok := h.clients[c.IDUsuario]; ok {
		delete(conns, c)
		if len(conns) == 0 {
			delete(h.clients, c.IDUsuario)
			isLast = true
		}
	}
	repo := h.repo
	h.mu.Unlock()

	close(c.Send)

	// Si cerró su última pestaña, marcar como offline en la DB
	if isLast && repo != nil {
		_ = repo.ClearUltimoPing(context.Background(), c.IDUsuario)
	}
}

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
			case c.Send <- data:
			default:
			}
		}
	}
}

func (c *NotifClient) WritePump() {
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

func (c *NotifClient) ReadPump(hub *NotificationHub) {
	defer func() {
		hub.Unregister(c)
		c.Conn.Close()
	}()

	// Poner un límite mayor para no cortar conexiones lentas o con lag de red.
	// El WritePump ya envía Pings nativos cada 30s y el browser responde con Pong.
	c.Conn.SetReadLimit(4096)
	_ = c.Conn.SetReadDeadline(time.Now().Add(5 * time.Minute))

	c.Conn.SetPongHandler(func(string) error {
		// Renovar el deadline cada vez que el cliente responde a nuestro Ping
		_ = c.Conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
		if hub.repo != nil {
			_ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
		}
		return nil
	})

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		// Cualquier mensaje recibido (incluyendo pings de Angular) actúa como un Heartbeat.
		// Esto actualiza el campo 'ultimo_ping' en la base de datos para marcar al usuario como 'online'.
		if hub.repo != nil {
			_ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
		}

		// Renovamos el deadline de lectura
		_ = c.Conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
	}
}
