package handlers

import (
	"errors"
	"net/http"

	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	if _, err := uuid.Parse(reporteID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	informanteID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuario no autenticado"})
		return
	}

	var req dto.CreateAvistamientoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.Create(c.Request.Context(), reporteID, informanteID, &req)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrReporteNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAvistamientoPropio), errors.Is(err, usecase.ErrReporteCerrado):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo crear el avistamiento"})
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
	if _, err := uuid.Parse(reporteID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	res, err := h.useCase.GetByReporteID(c.Request.Context(), reporteID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron obtener los avistamientos"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateEstado actualiza el estado de un avistamiento (aceptar/rechazar).
// @Summary      Aceptar o rechazar un avistamiento
// @Description  Permite al dueño del reporte o staff cambiar el estado de un avistamiento (1=aceptado, 2=pendiente, 3=rechazado)
// @Tags         avistamientos
// @Accept       json
// @Produce      json
// @Param        id   path      string                               true  "Avistamiento ID"
// @Param        body body      dto.UpdateAvistamientoEstadoRequest  true  "Nuevo estado"
// @Success      200  {object}  map[string]string
// @Router       /avistamientos/{id}/estado [put]
func (h *AvistamientoHandler) UpdateEstado(c *gin.Context) {
	sightingID := c.Param("id")
	if _, err := uuid.Parse(sightingID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de avistamiento inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuario no autenticado"})
		return
	}
	rolStr, _ := c.Get("rol")
	rol, _ := rolStr.(string)

	var req dto.UpdateAvistamientoEstadoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.useCase.UpdateEstado(c.Request.Context(), sightingID, idUsuario, rol, req.Estado)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrAvistamientoNoEncontrado), errors.Is(err, usecase.ErrReporteNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAvistamientoSinPermiso):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAvistamientoEstadoInval):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo actualizar el estado del avistamiento"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "estado del avistamiento actualizado con éxito"})
}

// Delete elimina físicamente un avistamiento.
// @Summary      Eliminar un avistamiento
// @Description  Permite al informante, dueño del reporte o staff eliminar un avistamiento
// @Tags         avistamientos
// @Param        id   path      string  true  "Avistamiento ID"
// @Success      200  {object}  map[string]string
// @Router       /avistamientos/{id} [delete]
func (h *AvistamientoHandler) Delete(c *gin.Context) {
	sightingID := c.Param("id")
	if _, err := uuid.Parse(sightingID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de avistamiento inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuario no autenticado"})
		return
	}
	rolStr, _ := c.Get("rol")
	rol, _ := rolStr.(string)

	err := h.useCase.Delete(c.Request.Context(), sightingID, idUsuario, rol)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrAvistamientoNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrAvistamientoSinPermiso):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo eliminar el avistamiento"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "avistamiento eliminado con éxito"})
}
