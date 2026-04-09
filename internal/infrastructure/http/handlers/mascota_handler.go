package handlers

import (
	"mascotas/internal/application/dto"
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
// @Param        reporte  body      dto.CreateReporteMascotaRequest  true  "Datos del reporte"
// @Success      201      {object}  dto.ReporteMascotaDTO
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/reportes/ [post]
func (h *ReporteMascotaHandler) Create(c *gin.Context) {
	var req dto.CreateReporteMascotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a Entidad
	reporte := entity.ReporteMascota{
		IDUsuario:                 req.IDUsuario,
		Tipo:                      req.Tipo,
		Raza:                      req.Raza,
		Nombre:                    req.Nombre,
		Sexo:                      req.Sexo,
		Tamanio:                    req.Tamanio,
		Color:                     req.Color,
		ColorSecundario:           req.ColorSecundario,
		Pelo:                      req.Pelo,
		CaracteristicasEspeciales: req.CaracteristicasEspeciales,
		Descripcion:               req.Descripcion,
		Latitud:                   req.Latitud,
		Longitud:                  req.Longitud,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
	}

	// El ID de usuario debería venir del token de autenticación (JWT)
	// Por ahora lo simulamos o dejamos que el bind maneje si viene en el JSON (pero lo ideal es sacarlo de la sesión)
	// reporte.IDUsuario = ... 

	if err := h.useCase.Create(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(reporte))
}

// GetAll godoc
// @Summary      Listar reportes de mascotas
// @Description  Obtiene una lista de todos los reportes registrados
// @Tags         reportes
// @Produce      json
// @Success      200      {array}   dto.ReporteMascotaDTO
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/reportes/ [get]
func (h *ReporteMascotaHandler) GetAll(c *gin.Context) {
	reportes, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTOList(reportes))
}

// GetByID godoc
// @Summary      Obtener reporte de mascota
// @Description  Obtiene los detalles de un reporte por su ID
// @Tags         reportes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  dto.ReporteMascotaDTO
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/reportes/{id} [get]
func (h *ReporteMascotaHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	reporte, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reporte no encontrado"})
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(*reporte))
}

// Update godoc
// @Summary      Actualizar reporte de mascota
// @Description  Actualiza los datos de un reporte existente
// @Tags         reportes
// @Accept       json
// @Produce      json
// @Param        id       path      string                          true  "ID del reporte"
// @Param        reporte  body      dto.UpdateReporteMascotaRequest  true  "Datos actualizados"
// @Success      200      {object}  dto.ReporteMascotaDTO
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/reportes/{id} [put]
func (h *ReporteMascotaHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateReporteMascotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a Entidad
	reporte := entity.ReporteMascota{
		IDReporteMascota:          id,
		IDUsuario:                 req.IDUsuario,
		Tipo:                      req.Tipo,
		Raza:                      req.Raza,
		Nombre:                    req.Nombre,
		Sexo:                      req.Sexo,
		Tamanio:                    req.Tamanio,
		Color:                     req.Color,
		ColorSecundario:           req.ColorSecundario,
		Pelo:                      req.Pelo,
		CaracteristicasEspeciales: req.CaracteristicasEspeciales,
		Descripcion:               req.Descripcion,
		Estado:                    req.Estado,
		Latitud:                   req.Latitud,
		Longitud:                  req.Longitud,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
	}
	if req.EstaArchivado != nil {
		reporte.EstaArchivado = *req.EstaArchivado
	}

	if err := h.useCase.Update(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(reporte))
}

// Delete godoc
// @Summary      Eliminar reporte de mascota
// @Description  Elimina un reporte por su ID
// @Tags         reportes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /api/v1/reportes/{id} [delete]
func (h *ReporteMascotaHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reporte eliminado correctamente"})
}
