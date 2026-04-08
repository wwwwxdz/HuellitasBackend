package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReporteMascotaHandler struct {
	useCase usecase.ReporteMascotaUseCase
}

func NewReporteMascotaHandler(uc usecase.ReporteMascotaUseCase) *ReporteMascotaHandler {
	return &ReporteMascotaHandler{useCase: uc}
}

// Create godoc
// @Summary      Crear un reporte de mascota
// @Description  Crea un nuevo reporte de mascota con los datos proporcionados
// @Tags         reportes
// @Accept       json
// @Produce      json
// @Param        reporte  body      entity.ReporteMascota  true  "Datos del reporte"
// @Success      201      {object}  entity.ReporteMascota
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /reportes/ [post]
func (h *ReporteMascotaHandler) Create(c *gin.Context) {
	var reporte entity.ReporteMascota
	if err := c.ShouldBindJSON(&reporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Create(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reporte)
}

// GetAll godoc
// @Summary      Listar reportes de mascotas
// @Description  Obtiene una lista de todos los reportes registrados
// @Tags         reportes
// @Produce      json
// @Success      200      {array}   entity.ReporteMascota
// @Failure      500      {object}  map[string]string
// @Router       /reportes/ [get]
func (h *ReporteMascotaHandler) GetAll(c *gin.Context) {
	reportes, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reportes)
}

// GetByID godoc
// @Summary      Obtener reporte de mascota
// @Description  Obtiene los detalles de un reporte por su ID
// @Tags         reportes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  entity.ReporteMascota
// @Failure      404  {object}  map[string]string
// @Router       /reportes/{id} [get]
func (h *ReporteMascotaHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	reporte, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reporte no encontrado"})
		return
	}

	c.JSON(http.StatusOK, reporte)
}

// Update godoc
// @Summary      Actualizar reporte de mascota
// @Description  Actualiza los datos de un reporte existente
// @Tags         reportes
// @Accept       json
// @Produce      json
// @Param        id       path      string                 true  "ID del reporte"
// @Param        reporte  body      entity.ReporteMascota  true  "Datos actualizados"
// @Success      200      {object}  entity.ReporteMascota
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /reportes/{id} [put]
func (h *ReporteMascotaHandler) Update(c *gin.Context) {
	var reporte entity.ReporteMascota
	if err := c.ShouldBindJSON(&reporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Update(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reporte)
}

// Delete godoc
// @Summary      Eliminar reporte de mascota
// @Description  Elimina un reporte por su ID
// @Tags         reportes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /reportes/{id} [delete]
func (h *ReporteMascotaHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reporte eliminado correctamente"})
}
