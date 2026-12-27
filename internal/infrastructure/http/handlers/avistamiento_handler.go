package handlers

import (
	"errors"
	"net/http"

	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"

	"github.com/gin-gonic/gin"
)

// AvistamientoHandler maneja las peticiones HTTP de avistamientos.
type AvistamientoHandler struct {
	useCase usecase.AvistamientoUseCase
}

// NewAvistamientoHandler crea una nueva instancia del controlador de avistamientos.
func NewAvistamientoHandler(useCase usecase.AvistamientoUseCase) *AvistamientoHandler {
	return &AvistamientoHandler{useCase: useCase}
}

// Create reporta un avistamiento para un reporte de mascota.
// @Summary      Reportar un avistamiento
// @Description  Reporta un nuevo avistamiento de una mascota perdida
// @Tags         avistamientos
// @Accept       json
// @Produce      json
// @Param        id   path      string                        true  "Reporte ID"
// @Param        body body      dto.CreateAvistamientoRequest  true  "Datos del avistamiento"
// @Success      201  {object}  dto.AvistamientoDTO
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /reportes/{id}/avistamientos [post]
func (h *AvistamientoHandler) Create(c *gin.Context) {
	reporteID := c.Param("id")
	informanteID, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuario no autenticado"})
		return
	}

	var req dto.CreateAvistamientoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.Create(c.Request.Context(), reporteID, informanteID.(string), &req)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrReporteNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAvistamientoPropio), errors.Is(err, usecase.ErrReporteCerrado):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, res)
}

// GetByReporte obtiene todos los avistamientos de un reporte de mascota.
// @Summary      Listar avistamientos de un reporte
// @Description  Obtiene la lista completa de avistamientos reportados de una mascota
// @Tags         avistamientos
// @Produce      json
// @Param        id   path      string  true  "Reporte ID"
// @Success      200  {array}   dto.AvistamientoDTO
// @Router       /reportes/{id}/avistamientos [get]
func (h *AvistamientoHandler) GetByReporte(c *gin.Context) {
	reporteID := c.Param("id")

	res, err := h.useCase.GetByReporteID(c.Request.Context(), reporteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateEstado actualiza el estado de un avistamiento (aceptar/rechazar).
// @Summary      Aceptar o rechazar un avistamiento
// @Description  Permite cambiar el estado de un avistamiento ('aceptado', 'rechazado')
// @Tags         avistamientos
// @Accept       json
// @Produce      json
// @Param        id   path      string                               true  "Avistamiento ID"
// @Param        body body      dto.UpdateAvistamientoEstadoRequest  true  "Nuevo estado"
// @Success      200  {object}  map[string]string
// @Router       /avistamientos/{id}/estado [put]
func (h *AvistamientoHandler) UpdateEstado(c *gin.Context) {
	sightingID := c.Param("id")

	var req dto.UpdateAvistamientoEstadoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.useCase.UpdateEstado(c.Request.Context(), sightingID, req.Estado)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "estado del avistamiento actualizado con éxito"})
}

// Delete elimina físicamente un avistamiento.
// @Summary      Eliminar un avistamiento
// @Description  Elimina permanentemente un avistamiento del sistema
// @Tags         avistamientos
// @Param        id   path      string  true  "Avistamiento ID"
// @Success      200  {object}  map[string]string
// @Router       /avistamientos/{id} [delete]
func (h *AvistamientoHandler) Delete(c *gin.Context) {
	sightingID := c.Param("id")

	err := h.useCase.Delete(c.Request.Context(), sightingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "avistamiento eliminado con éxito"})
}
