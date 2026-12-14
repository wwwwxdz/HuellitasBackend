package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AmistadHandler struct {
	useCase usecase.AmistadUseCase
}

func NewAmistadHandler(uc usecase.AmistadUseCase) *AmistadHandler {
	return &AmistadHandler{useCase: uc}
}

func (h *AmistadHandler) EnviarSolicitud(c *gin.Context) {
	idSolicitante, _ := c.Get("id_usuario")
	var req dto.EnviarSolicitudAmistadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	amistad, err := h.useCase.EnviarSolicitud(c.Request.Context(), idSolicitante.(string), req.IDReceptor)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, dto.ToAmistadDTO(*amistad))
}

func (h *AmistadHandler) Aceptar(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistad, err := h.useCase.Aceptar(c.Request.Context(), c.Param("id"), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.ToAmistadDTO(*amistad))
}

func (h *AmistadHandler) Rechazar(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistad, err := h.useCase.Rechazar(c.Request.Context(), c.Param("id"), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.ToAmistadDTO(*amistad))
}

func (h *AmistadHandler) Eliminar(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	if err := h.useCase.Eliminar(c.Request.Context(), c.Param("id"), idUsuario.(string)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "amistad eliminada correctamente"})
}

func (h *AmistadHandler) GetSolicitudesRecibidas(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistades, err := h.useCase.GetSolicitudesRecibidas(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": dto.ToAmistadDTOList(amistades), "total": len(amistades)})
}

func (h *AmistadHandler) GetSolicitudesEnviadas(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistades, err := h.useCase.GetSolicitudesEnviadas(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": dto.ToAmistadDTOList(amistades), "total": len(amistades)})
}

func (h *AmistadHandler) GetAmigos(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistades, err := h.useCase.GetAmigos(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": dto.ToAmistadDTOList(amistades), "total": len(amistades)})
}

func (h *AmistadHandler) GetEstadoConUsuario(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	amistad, err := h.useCase.GetEstadoConUsuario(c.Request.Context(), idUsuario.(string), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if amistad == nil {
		c.JSON(http.StatusOK, gin.H{"estado": "ninguna", "amistad": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"estado": string(amistad.Estado), "amistad": dto.ToAmistadDTO(*amistad)})
}
