package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NotificacionHandler struct {
	useCase usecase.NotificacionUseCase
	hub     *ws.NotificationHub
}

func NewNotificacionHandler(uc usecase.NotificacionUseCase, hub *ws.NotificationHub) *NotificacionHandler {
	return &NotificacionHandler{
		useCase: uc,
		hub:     hub,
	}
}

func (h *NotificacionHandler) GetMisNotificaciones(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	notifs, total, err := h.useCase.ObtenerMisNotificaciones(c.Request.Context(), idUsuario.(string), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  notifs,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *NotificacionHandler) MarcarLeida(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.MarcarComoLeida(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación marcada como leída"})
}

func (h *NotificacionHandler) MarcarTodasLeidas(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	if err := h.useCase.MarcarTodasComoLeidas(c.Request.Context(), idUsuario.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "todas las notificaciones marcadas como leídas"})
}

func (h *NotificacionHandler) GetConteoNoLeidas(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	count, err := h.useCase.ObtenerConteoNoLeidas(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *NotificacionHandler) ConectarWS(c *gin.Context) {
	// El id_usuario ya viene del middleware JWT
	idUsuario, ok := c.Get("id_usuario")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autorizado"})
		return
	}

	conn, err := ws.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &ws.NotifClient{
		IDUsuario: idUsuario.(string),
		Conn:      conn,
		Send:      make(chan []byte, 256),
	}

	h.hub.Register(client)

	// Enviar conteo inicial al conectar
	count, _ := h.useCase.ObtenerConteoNoLeidas(c.Request.Context(), idUsuario.(string))
	h.hub.NotificarUsuario(idUsuario.(string), ws.NotificacionWSMessage{
		Tipo:    "CONTEO",
		Payload: count,
	})

	go client.WritePump()
	go client.ReadPump(h.hub)
}
func (h *NotificacionHandler) Ocultar(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.OcultarNotificacion(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación ocultada"})
}

func (h *NotificacionHandler) Eliminar(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.EliminarNotificacion(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación eliminada"})
}
