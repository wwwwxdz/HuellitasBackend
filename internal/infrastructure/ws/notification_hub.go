package ws

import (
	"context"
	"encoding/json"
	"mascotas/internal/domain/repository"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// isOriginAllowed replica la política de orígenes permitidos del router HTTP para evitar CSWSH.
func isOriginAllowed(origin string) bool {
	if origin == "" {
		// Clientes nativos (Flutter/móvil) no envían cabecera Origin
		return true
	}
	cleanOrigin := strings.TrimSuffix(origin, "/")
	if strings.HasPrefix(cleanOrigin, "http://localhost:") ||
		strings.HasPrefix(cleanOrigin, "http://127.0.0.1:") ||
		strings.HasPrefix(cleanOrigin, "http://192.168.") ||
		strings.HasSuffix(cleanOrigin, ".netlify.app") {
		return true
	}
	if envOrigins := os.Getenv("ALLOWED_ORIGINS"); envOrigins != "" {
		for _, o := range strings.Split(envOrigins, ",") {
			allowed := strings.TrimSuffix(strings.TrimSpace(o), "/")
			if allowed == cleanOrigin || allowed == "*" {
				return true
			}
		}
	}
	return false
}

// Upgrader es la configuración compartida para mejorar conexiones HTTP a WebSocket.
var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return isOriginAllowed(r.Header.Get("Origin"))
	},
}

// NotificacionWSMessage es el sobre que viaja por el WebSocket.
type NotificacionWSMessage struct {
	Tipo    string      `json:"tipo"` // "NOTIFICACION" | "CONTEO" | "PING"
	Payload interface{} `json:"payload"`
}

type NotifClient struct {
	IDUsuario      string
	IDOrganizacion string // vacío si está en modo personal
	Conn           *websocket.Conn
	Send           chan []byte
	closeOnce      sync.Once
}

func (c *NotifClient) closeSend() {
	c.closeOnce.Do(func() {
		close(c.Send)
	})
}

// NotificationHub gestiona las conexiones WebSocket globales por usuario y por organización.
type NotificationHub struct {
	mu         sync.RWMutex
	clients    map[string]map[*NotifClient]struct{} // idUsuario -> set de conexiones
	orgClients map[string]map[*NotifClient]struct{} // idOrganizacion -> set de conexiones
	repo       repository.UsuarioRepository
}

var notifHubInstance *NotificationHub
var notifHubOnce sync.Once

// GetNotificationHub devuelve el singleton del hub de notificaciones.
func GetNotificationHub() *NotificationHub {
	notifHubOnce.Do(func() {
		notifHubInstance = &NotificationHub{
			clients:    make(map[string]map[*NotifClient]struct{}),
			orgClients: make(map[string]map[*NotifClient]struct{}),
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
	if c.IDOrganizacion != "" {
		if h.orgClients[c.IDOrganizacion] == nil {
			h.orgClients[c.IDOrganizacion] = make(map[*NotifClient]struct{})
		}
		h.orgClients[c.IDOrganizacion][c] = struct{}{}
	}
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

func (h *NotificationHub) Unregister(c *NotifClient) {
	h.mu.Lock()
	isLast := false
	if conns, ok := h.clients[c.IDUsuario]; ok {
		if _, exists := conns[c]; exists {
			delete(conns, c)
			c.closeSend()
		}
		if len(conns) == 0 {
			delete(h.clients, c.IDUsuario)
			isLast = true
		}
	} else {
		c.closeSend()
	}
	if c.IDOrganizacion != "" {
		if oconns, ok := h.orgClients[c.IDOrganizacion]; ok {
			delete(oconns, c)
			if len(oconns) == 0 {
				delete(h.orgClients, c.IDOrganizacion)
			}
		}
	}
	repo := h.repo
	h.mu.Unlock()

	// Solo marcar offline si tampoco tiene sesiones activas en ChatHub
	if isLast && repo != nil && !GetChatHub().IsUserConnected(c.IDUsuario) {
		uid := c.IDUsuario
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = repo.ClearUltimoPing(ctx, uid)
		}()
	}
}

// DisconnectUser cierra todas las conexiones WebSocket de notificaciones de un usuario (ej. al hacer logout o baneo).
func (h *NotificationHub) DisconnectUser(idUsuario string) {
	h.mu.Lock()
	conns := h.clients[idUsuario]
	delete(h.clients, idUsuario)
	for c := range conns {
		if c.IDOrganizacion != "" {
			if oconns, ok := h.orgClients[c.IDOrganizacion]; ok {
				delete(oconns, c)
				if len(oconns) == 0 {
					delete(h.orgClients, c.IDOrganizacion)
				}
			}
		}
		c.closeSend()
	}
	h.mu.Unlock()

	for c := range conns {
		_ = c.Conn.Close()
	}
}

// IsOrgConnected indica si al menos un miembro está conectado a la bandeja WS de esa organización.
func (h *NotificationHub) IsOrgConnected(idOrganizacion string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.orgClients[idOrganizacion]) > 0
}

// IsConnected indica si el usuario tiene al menos una conexión WebSocket activa.
func (h *NotificationHub) IsConnected(idUsuario string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[idUsuario]) > 0
}

// FilterConnected devuelve únicamente los IDs de usuario que tienen sesión WebSocket activa.
func (h *NotificationHub) FilterConnected(ids []string) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	connected := make([]string, 0)
	for _, id := range ids {
		if len(h.clients[id]) > 0 {
			connected = append(connected, id)
		}
	}
	return connected
}

// SendToClient envía un mensaje de forma segura (verificando que el cliente siga registrado bajo RLock).
func (h *NotificationHub) SendToClient(c *NotifClient, msg NotificacionWSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if conns, ok := h.clients[c.IDUsuario]; ok {
		if _, registered := conns[c]; registered {
			select {
			case c.Send <- data:
			default:
			}
		}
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
			// Las conexiones en modo organización reciben su propia bandeja
			if c.IDOrganizacion != "" {
				continue
			}
			select {
			case c.Send <- data:
			default:
			}
		}
	}
}

// NotificarOrganizacion difunde una notificación o conteo a todos los miembros conectados a esa organización.
func (h *NotificationHub) NotificarOrganizacion(idOrganizacion string, msg NotificacionWSMessage) {
	if idOrganizacion == "" {
		return
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	if conns, ok := h.orgClients[idOrganizacion]; ok {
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
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		if hub.repo != nil {
			_ = hub.repo.UpdateUltimoPing(context.Background(), c.IDUsuario)
		}
		_ = c.Conn.SetReadDeadline(time.Now().Add(75 * time.Second))
	}
}
