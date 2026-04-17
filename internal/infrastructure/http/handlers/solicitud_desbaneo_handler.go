package handlers

import (
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SolicitudDesbaNeoHandler struct {
	useCase usecase.SolicitudDesbaNeoUseCase
}

func NewSolicitudDesbaNeoHandler(uc usecase.SolicitudDesbaNeoUseCase) *SolicitudDesbaNeoHandler {
	return &SolicitudDesbaNeoHandler{uc}
}

// Crear godoc
// @Summary      Enviar solicitud de desbaneo
// @Description  El usuario baneado envía su apelación con mensaje e imágenes (mínimo 4). Solo se permite una solicitud por usuario.
// @Tags         solicitudes-desbaneo
// @Accept       json
// @Produce      json
// @Param        body  body  dto.CreateSolicitudDesbaNeoRequest  true  "Solicitud"
// @Success      201   {object}  dto.SolicitudDesbaNeoDTO
// @Failure      400   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Router       /solicitudes-desbaneo [post]
func (h *SolicitudDesbaNeoHandler) Crear(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")

	var req dto.CreateSolicitudDesbaNeoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	s, err := h.useCase.Crear(c.Request.Context(), idUsuario.(string), req.Mensaje, req.Imagenes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToSolicitudDesbaNeoDTO(*s))
}

// GetMia godoc
// @Summary      Ver mi solicitud de desbaneo
// @Description  Devuelve la solicitud del usuario autenticado si existe
// @Tags         solicitudes-desbaneo
// @Produce      json
// @Success      200  {object}  dto.SolicitudDesbaNeoDTO
// @Failure      404  {object}  map[string]string
// @Router       /solicitudes-desbaneo/mia [get]
func (h *SolicitudDesbaNeoHandler) GetMia(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")

	s, err := h.useCase.GetByUsuario(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"solicitud": nil})
		return
	}

	c.JSON(http.StatusOK, dto.ToSolicitudDesbaNeoDTO(*s))
}

// GetAll godoc
// @Summary      Listar solicitudes de desbaneo
// @Description  Admin/moderador lista todas las solicitudes, filtrables por estado
// @Tags         solicitudes-desbaneo
// @Produce      json
// @Param        estado  query  string  false  "Estado: pendiente | aceptado | rechazado"
// @Success      200  {array}  dto.SolicitudDesbaNeoDTO
// @Router       /api/v1/solicitudes-desbaneo [get]
func (h *SolicitudDesbaNeoHandler) GetAll(c *gin.Context) {
	estado := c.Query("estado")

	solicitudes, err := h.useCase.GetAll(c.Request.Context(), estado)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	dtos := make([]dto.SolicitudDesbaNeoDTO, len(solicitudes))
	for i, s := range solicitudes {
		dtos[i] = dto.ToSolicitudDesbaNeoDTO(s)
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
// @Param        body  body  dto.ResolverSolicitudDesbaNeoRequest    true  "Resolución"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /api/v1/solicitudes-desbaneo/{id}/resolver [put]
func (h *SolicitudDesbaNeoHandler) Resolver(c *gin.Context) {
	id := c.Param("id")
	idModerador, _ := c.Get("id_usuario")

	var req dto.ResolverSolicitudDesbaNeoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	estado, err := req.EstadoNormalizado()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Resolver(c.Request.Context(), id, idModerador.(string), estado, req.Respuesta); err != nil {
		log.Printf("[Resolver] ERROR id=%s moderador=%s estado=%s: %v", id, idModerador, estado, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Devolver la solicitud actualizada
	updated, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"mensaje": "solicitud resuelta"})
		return
	}
	c.JSON(http.StatusOK, dto.ToSolicitudDesbaNeoDTO(*updated))
}
