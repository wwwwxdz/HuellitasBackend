package handlers

import (
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SolicitudDesbaneoHandler struct {
	useCase usecase.SolicitudDesbaneoUseCase
}

func NewSolicitudDesbaneoHandler(uc usecase.SolicitudDesbaneoUseCase) *SolicitudDesbaneoHandler {
	return &SolicitudDesbaneoHandler{uc}
}

// Crear godoc
// @Summary      Enviar solicitud de desbaneo
// @Description  El usuario baneado envía su apelación con mensaje e imágenes (mínimo 4). Solo se permite una solicitud por usuario.
// @Tags         solicitudes-desbaneo
// @Accept       json
// @Produce      json
// @Param        body  body  dto.CreateSolicitudDesbaneoRequest  true  "Solicitud"
// @Success      201   {object}  dto.SolicitudDesbaneoDTO
// @Failure      400   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Router       /solicitudes-desbaneo [post]
func (h *SolicitudDesbaneoHandler) Crear(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateSolicitudDesbaneoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s, err := h.useCase.Crear(c.Request.Context(), idUsuario, req.Mensaje, req.Imagenes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToSolicitudDesbaneoDTO(*s))
}

// GetMia godoc
// @Summary      Ver mi solicitud de desbaneo
// @Description  Devuelve la solicitud del usuario autenticado si existe
// @Tags         solicitudes-desbaneo
// @Produce      json
// @Success      200  {object}  dto.SolicitudDesbaneoDTO
// @Failure      404  {object}  map[string]string
// @Router       /solicitudes-desbaneo/mia [get]
func (h *SolicitudDesbaneoHandler) GetMia(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	s, err := h.useCase.GetByUsuario(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"solicitud": nil})
		return
	}

	c.JSON(http.StatusOK, dto.ToSolicitudDesbaneoDTO(*s))
}

// GetAll godoc
// @Summary      Listar solicitudes de desbaneo
// @Description  Admin/moderador lista todas las solicitudes, filtrables por estado
// @Tags         solicitudes-desbaneo
// @Produce      json
// @Param        estado  query  string  false  "Estado: pendiente | aceptado | rechazado"
// @Success      200  {array}  dto.SolicitudDesbaneoDTO
// @Router       /api/v1/solicitudes-desbaneo [get]
func (h *SolicitudDesbaneoHandler) GetAll(c *gin.Context) {
	estado := c.Query("estado")

	solicitudes, err := h.useCase.GetAll(c.Request.Context(), estado)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	dtos := make([]dto.SolicitudDesbaneoDTO, len(solicitudes))
	for i, s := range solicitudes {
		dtos[i] = dto.ToSolicitudDesbaneoDTO(s)
	}
	c.JSON(http.StatusOK, gin.H{"data": dtos, "total": len(dtos)})
}

// Resolver godoc
// @Summary      Resolver solicitud de desbaneo
// @Description  Moderador/admin acepta o rechaza una solicitud. Si se acepta, el usuario es desbaneado automáticamente.
// @Tags         solicitudes-desbaneo
// @Accept       json
// @Produce      json
// @Param        id    path  string                                  true  "ID de la solicitud"
// @Param        body  body  dto.ResolverSolicitudDesbaneoRequest    true  "Resolución"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /api/v1/solicitudes-desbaneo/{id}/resolver [put]
func (h *SolicitudDesbaneoHandler) Resolver(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de solicitud inválido"})
		return
	}
	idModerador, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	log.Printf("[API] Ejecutando: RESOLVER SOLICITUD DESBANEO (id=%s, moderador=%s)", id, idModerador)

	var req dto.ResolverSolicitudDesbaneoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[API] Error BindJSON en Resolver: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	estado, err := req.EstadoNormalizado()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Resolver(c.Request.Context(), id, idModerador, estado, req.Respuesta); err != nil {
		log.Printf("[API] ERROR en UseCase.Resolver id=%s moderador=%s estado=%s: %v", id, idModerador, estado, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al procesar la solicitud: " + err.Error()})
		return
	}

	// Devolver la solicitud actualizada
	updated, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"mensaje": "solicitud resuelta"})
		return
	}
	c.JSON(http.StatusOK, dto.ToSolicitudDesbaneoDTO(*updated))
}
