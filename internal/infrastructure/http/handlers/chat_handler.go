package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ChatHandler maneja los endpoints REST y WebSocket de chat.
type ChatHandler struct {
	useCase  usecase.ChatUseCase
	userRepo repository.UsuarioRepository
	hub      *ws.ChatHub
}

func NewChatHandler(uc usecase.ChatUseCase, userRepo repository.UsuarioRepository) *ChatHandler {
	return &ChatHandler{
		useCase:  uc,
		userRepo: userRepo,
		hub:      ws.GetChatHub(),
	}
}

func handleChatError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrChatNoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrChatSinAcceso), errors.Is(err, usecase.ErrUsuarioBloqueado):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrChatMismoUsuario), errors.Is(err, usecase.ErrMensajeInvalido):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

func (h *ChatHandler) ObtenerOCrearChat(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := uuid.Parse(req.IDUsuarioDos); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_usuario_dos inválido"})
		return
	}

	chat, err := h.useCase.ObtenerOCrearChat(c.Request.Context(), idUsuario, req.IDUsuarioDos)
	if err != nil {
		handleChatError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToChatDTO(chat))
}

func (h *ChatHandler) GetMisChats(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	chats, err := h.useCase.GetMisChats(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron obtener los chats"})
		return
	}
	dtos := make([]dto.ChatDTO, len(chats))
	for i, ch := range chats {
		dtos[i] = *dto.ToChatDTO(&ch)
	}
	c.JSON(http.StatusOK, gin.H{"data": dtos, "total": len(dtos)})
}

func (h *ChatHandler) GetUnreadCount(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	count, err := h.useCase.GetUnreadCount(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo obtener el conteo de mensajes no leídos"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *ChatHandler) GetMensajes(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	idChat := c.Param("id")
	if _, err := uuid.Parse(idChat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de chat inválido"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 30
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	mensajes, total, err := h.useCase.GetMensajes(c.Request.Context(), idChat, idUsuario, limit, offset)
	if err != nil {
		handleChatError(c, err)
		return
	}
	dtos := make([]dto.MensajeDTO, len(mensajes))
	for i, m := range mensajes {
		dtos[i] = dto.ToMensajeDTO(m)
	}
	c.JSON(http.StatusOK, gin.H{
		"data": dtos, "total": total, "page": page, "limit": limit, "has_more": int64(page*limit) < total,
	})
}

func (h *ChatHandler) MarcarLeidos(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	idChat := c.Param("id")
	if _, err := uuid.Parse(idChat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de chat inválido"})
		return
	}

	if err := h.useCase.MarcarLeidos(c.Request.Context(), idChat, idUsuario); err != nil {
		handleChatError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "mensajes marcados como leídos"})
}

func (h *ChatHandler) OcultarChat(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	idChat := c.Param("id")
	if _, err := uuid.Parse(idChat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de chat inválido"})
		return
	}

	if err := h.useCase.OcultarChat(c.Request.Context(), idChat, idUsuario); err != nil {
		handleChatError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "chat ocultado exitosamente"})
}

func (h *ChatHandler) ConectarWS(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autorizado"})
		return
	}

	idChat := c.Param("id")
	if _, err := uuid.Parse(idChat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de chat inválido"})
		return
	}

	// Validar si el usuario tiene restricciones activas para chatear o está baneado
	usuario, err := h.userRepo.GetByID(c.Request.Context(), idUsuario)
	if err == nil && usuario != nil {
		if usuario.EstaBaneado {
			c.JSON(http.StatusForbidden, gin.H{
				"error":  "usuario baneado",
				"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
			})
			return
		}
		if det, restricted := usuario.Restricciones.GetActiveRestriccion("chat"); restricted {
			c.JSON(http.StatusForbidden, gin.H{
				"error":         "acción restringida",
				"message":       "Tienes una restricción temporal para chatear debido a reportes previos.",
				"tipo":          "chat",
				"motivo":        det.Motivo,
				"baneado_hasta": det.BaneadoHasta.Format(time.RFC3339),
				"baneado_en":    det.BaneadoEn.Format(time.RFC3339),
			})
			return
		}
	}

	if _, err := h.useCase.GetByID(c.Request.Context(), idChat, idUsuario); err != nil {
		handleChatError(c, err)
		return
	}

	conn, err := ws.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[WS] error upgrade: %v", err)
		return
	}

	cl := &ws.Client{
		IDUsuario: idUsuario,
		IDChat:    idChat,
		Conn:      conn,
		Send:      make(chan []byte, 64),
	}
	h.hub.Register(cl)

	go cl.WritePump()
	h.hub.SendToClient(cl, ws.WSMessage{
		Tipo:   "connected",
		IDChat: idChat,
	})

	cl.ReadPump(h.hub,
		func(idChat, idRemitente, contenido, tipo string, idReporte *string) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			usuario, err := h.userRepo.GetByID(ctx, idRemitente)
			if err == nil && usuario != nil {
				if usuario.EstaBaneado {
					errorPayload, _ := json.Marshal(gin.H{
						"error":  "usuario baneado",
						"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
					})
					h.hub.SendToUser(idChat, ws.WSMessage{
						Tipo:    "error",
						IDChat:  idChat,
						Payload: errorPayload,
					}, idRemitente)
					return
				}
				if det, restricted := usuario.Restricciones.GetActiveRestriccion("chat"); restricted {
					errorPayload, _ := json.Marshal(gin.H{
						"error":         "acción restringida",
						"message":       "Tienes una restricción temporal para chatear debido a reportes previos.",
						"tipo":          "chat",
						"motivo":        det.Motivo,
						"baneado_hasta": det.BaneadoHasta.Format(time.RFC3339),
						"baneado_en":    det.BaneadoEn.Format(time.RFC3339),
					})
					h.hub.SendToUser(idChat, ws.WSMessage{
						Tipo:    "error",
						IDChat:  idChat,
						Payload: errorPayload,
					}, idRemitente)
					return
				}
			}

			m, err := h.useCase.EnviarMensaje(ctx, idChat, idRemitente, contenido, tipo, idReporte)
			if err != nil {
				errorPayload, _ := json.Marshal(gin.H{"error": err.Error()})
				h.hub.SendToUser(idChat, ws.WSMessage{
					Tipo:    "error",
					IDChat:  idChat,
					Payload: errorPayload,
				}, idRemitente)
				return
			}
			mensajeDTO := dto.ToMensajeDTO(*m)
			payload, _ := json.Marshal(mensajeDTO)
			h.hub.BroadcastAll(idChat, ws.WSMessage{Tipo: "mensaje", IDChat: idChat, Payload: payload})
		},
		func(idChat, idUsuario string) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := h.useCase.MarcarLeidos(ctx, idChat, idUsuario); err == nil {
				h.hub.Broadcast(idChat, ws.WSMessage{Tipo: "leido", IDChat: idChat}, idUsuario)
			}
		},
	)
}

func (h *ChatHandler) EnviarMensaje(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	idChat := c.Param("id")
	if _, err := uuid.Parse(idChat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de chat inválido"})
		return
	}

	var req dto.CreateMensajeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tipo := req.Tipo
	if tipo == "" {
		tipo = "texto"
	}
	m, err := h.useCase.EnviarMensaje(c.Request.Context(), idChat, idUsuario, req.Contenido, tipo, req.IDReporteMascota)
	if err != nil {
		handleChatError(c, err)
		return
	}
	mensajeDTO := dto.ToMensajeDTO(*m)
	payload, _ := json.Marshal(mensajeDTO)
	h.hub.BroadcastAll(idChat, ws.WSMessage{Tipo: "mensaje", IDChat: idChat, Payload: payload})
	c.JSON(http.StatusCreated, mensajeDTO)
}
