package handlers

import (
	"context"
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

func getAuthUserID(c *gin.Context) (string, bool) {
	raw, exists := c.Get("id_usuario")
	if !exists {
		return "", false
	}
	id, ok := raw.(string)
	return id, ok && id != ""
}

func (h *NotificacionHandler) GetMisNotificaciones(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	notifs, total, err := h.useCase.ObtenerMisNotificaciones(c.Request.Context(), idUsuario, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron obtener las notificaciones"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  dto.ToNotificacionDTOList(notifs),
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *NotificacionHandler) MarcarLeida(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de notificación inválido"})
		return
	}

	if err := h.useCase.MarcarComoLeida(c.Request.Context(), id, idUsuario); err != nil {
		if errors.Is(err, usecase.ErrNotificacionNoEncontrada) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo marcar como leída"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación marcada como leída"})
}

func (h *NotificacionHandler) MarcarTodasLeidas(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	if err := h.useCase.MarcarTodasComoLeidas(c.Request.Context(), idUsuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron marcar las notificaciones como leídas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "todas las notificaciones marcadas como leídas"})
}

func (h *NotificacionHandler) GetConteoNoLeidas(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	count, err := h.useCase.ObtenerConteoNoLeidas(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo obtener el conteo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *NotificacionHandler) ConectarWS(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autorizado"})
		return
	}

	conn, err := ws.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &ws.NotifClient{
		IDUsuario: idUsuario,
		Conn:      conn,
		Send:      make(chan []byte, 256),
	}

	h.hub.Register(client)

	go client.WritePump()
	go client.ReadPump(h.hub)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if count, err := h.useCase.ObtenerConteoNoLeidas(ctx, idUsuario); err == nil {
		h.hub.SendToClient(client, ws.NotificacionWSMessage{
			Tipo:    "CONTEO",
			Payload: count,
		})
	}
}

func (h *NotificacionHandler) Ocultar(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de notificación inválido"})
		return
	}

	if err := h.useCase.OcultarNotificacion(c.Request.Context(), id, idUsuario); err != nil {
		if errors.Is(err, usecase.ErrNotificacionNoEncontrada) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo ocultar la notificación"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación ocultada"})
}

func (h *NotificacionHandler) Eliminar(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de notificación inválido"})
		return
	}

	if err := h.useCase.EliminarNotificacion(c.Request.Context(), id, idUsuario); err != nil {
		if errors.Is(err, usecase.ErrNotificacionNoEncontrada) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo eliminar la notificación"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notificación eliminada"})
}

func (h *NotificacionHandler) OcultarTodas(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	if err := h.useCase.OcultarTodasNotificaciones(c.Request.Context(), idUsuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron limpiar las notificaciones"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "todas las notificaciones eliminadas"})
}
