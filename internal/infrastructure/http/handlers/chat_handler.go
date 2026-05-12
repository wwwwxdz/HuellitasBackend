package handlers

import (
	"encoding/json"
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ChatHandler maneja los endpoints REST y WebSocket de chat.
type ChatHandler struct {
	useCase usecase.ChatUseCase
	hub     *ws.ChatHub
}

func NewChatHandler(uc usecase.ChatUseCase) *ChatHandler {
	return &ChatHandler{
		useCase: uc,
		hub:     ws.GetChatHub(),
	}
}

func (h *ChatHandler) ObtenerOCrearChat(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	var req dto.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	chat, err := h.useCase.ObtenerOCrearChat(c.Request.Context(), idUsuario.(string), req.IDUsuarioDos)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.ToChatDTO(chat))
}

func (h *ChatHandler) GetMisChats(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	chats, err := h.useCase.GetMisChats(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dtos := make([]dto.ChatDTO, len(chats))
	for i, ch := range chats {
		dtos[i] = *dto.ToChatDTO(&ch)
	}
	c.JSON(http.StatusOK, gin.H{"data": dtos, "total": len(dtos)})
}

func (h *ChatHandler) GetMensajes(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	idChat := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	if page < 1 { page = 1 }
	offset := (page - 1) * limit
	mensajes, total, err := h.useCase.GetMensajes(c.Request.Context(), idChat, idUsuario.(string), limit, offset)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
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
	idUsuario, _ := c.Get("id_usuario")
	idChat := c.Param("id")
	if err := h.useCase.MarcarLeidos(c.Request.Context(), idChat, idUsuario.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "mensajes marcados como leídos"})
}

func (h *ChatHandler) OcultarChat(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	idChat := c.Param("id")
	if err := h.useCase.OcultarChat(c.Request.Context(), idChat, idUsuario.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "chat ocultado exitosamente"})
}

func (h *ChatHandler) ConectarWS(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	idChat := c.Param("id")
	if _, err := h.useCase.GetByID(c.Request.Context(), idChat, idUsuario.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	conn, err := ws.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[WS] error upgrade: %v", err)
		return
	}
	cl := &ws.Client{
		IDUsuario: idUsuario.(string),
		IDChat:    idChat,
		Conn:      conn,
		Send:      make(chan []byte, 64),
	}
	h.hub.Register(cl)
	
	// Enviar confirmación de conexión para que el cliente sepa que ya puede enviar
	connectedMsg, _ := json.Marshal(ws.WSMessage{
		Tipo:   "connected",
		IDChat: idChat,
	})
	cl.Send <- connectedMsg

	go cl.WritePump()
	cl.ReadPump(h.hub,
		func(idChat, idRemitente, contenido string) {
			m, err := h.useCase.EnviarMensaje(c.Request.Context(), idChat, idRemitente, contenido, "texto", nil)
			if err != nil { return }
			mensajeDTO := dto.ToMensajeDTO(*m)
			payload, _ := json.Marshal(mensajeDTO)
			h.hub.BroadcastAll(idChat, ws.WSMessage{Tipo: "mensaje", IDChat: idChat, Payload: payload})
		},
		func(idChat, idUsuario string) {
			_ = h.useCase.MarcarLeidos(c.Request.Context(), idChat, idUsuario)
			h.hub.Broadcast(idChat, ws.WSMessage{Tipo: "leido", IDChat: idChat}, idUsuario)
		},
	)
}

func (h *ChatHandler) EnviarMensaje(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	idChat := c.Param("id")
	var req dto.CreateMensajeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tipo := req.Tipo
	if tipo == "" { tipo = "texto" }
	m, err := h.useCase.EnviarMensaje(c.Request.Context(), idChat, idUsuario.(string), req.Contenido, tipo, req.IDReporteMascota)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	mensajeDTO := dto.ToMensajeDTO(*m)
	payload, _ := json.Marshal(mensajeDTO)
	h.hub.BroadcastAll(idChat, ws.WSMessage{Tipo: "mensaje", IDChat: idChat, Payload: payload})
	c.JSON(http.StatusCreated, mensajeDTO)
}
