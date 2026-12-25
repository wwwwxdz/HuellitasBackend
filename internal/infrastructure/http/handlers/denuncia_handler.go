package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type DenunciaHandler struct {
	useCase usecase.DenunciaUseCase
}

func NewDenunciaHandler(uc usecase.DenunciaUseCase) *DenunciaHandler {
	return &DenunciaHandler{useCase: uc}
}

// Crear godoc
// @Summary      Crear una denuncia
// @Description  Permite a cualquier usuario autenticado denunciar un reporte, comentario, perfil o chat
// @Tags         denuncias
// @Accept       json
// @Produce      json
// @Param        denuncia  body      dto.CrearDenunciaRequest  true  "Datos de la denuncia"
// @Success      201       {object}  dto.DenunciaDTO
// @Failure      400       {object}  map[string]string
// @Failure      401       {object}  map[string]string
// @Failure      409       {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/denuncias [post]
func (h *DenunciaHandler) Crear(c *gin.Context) {
	var req dto.CrearDenunciaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idDenunciante, _ := c.Get("id_usuario")

	denuncia, err := h.useCase.Crear(c.Request.Context(), idDenunciante.(string), usecase.CrearDenunciaInput{
		TipoObjetivo: req.TipoObjetivo,
		IDObjetivo:   req.IDObjetivo,
		Motivo:       req.Motivo,
		Descripcion:  req.Descripcion,
	})
	if err != nil {
		// Denuncia duplicada
		if err.Error() == "ya has denunciado este contenido anteriormente" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToDenunciaDTO(*denuncia))
}

// GetAll godoc
// @Summary      Listar denuncias
// @Description  Devuelve todas las denuncias con filtros opcionales (solo moderadores y admins)
// @Tags         denuncias
// @Produce      json
// @Param        page          query  int     false  "Página (default 1)"
// @Param        limit         query  int     false  "Resultados por página (default 20)"
// @Param        tipo_objetivo query  string  false  "Filtrar por tipo: reporte | comentario | perfil | chat"
// @Param        id_objetivo   query  string  false  "Filtrar por ID del objetivo"
// @Param        estado        query  string  false  "Filtrar por estado: pendiente | revisada | descartada"
// @Success      200  {object}  dto.DenunciaListResponse
// @Failure      401  {object}  map[string]string
// @Failure      403  {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/denuncias [get]
func (h *DenunciaHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	var fechaInicio, fechaFin *time.Time
	if fiStr := c.Query("fecha_inicio"); fiStr != "" {
		if t, err := time.Parse(time.RFC3339, fiStr); err == nil {
			fechaInicio = &t
		} else if t, err := time.Parse("2006-01-02", fiStr); err == nil {
			fechaInicio = &t
		}
	}
	if ffStr := c.Query("fecha_fin"); ffStr != "" {
		if t, err := time.Parse(time.RFC3339, ffStr); err == nil {
			fechaFin = &t
		} else if t, err := time.Parse("2006-01-02", ffStr); err == nil {
			tEnd := t.Add(24*time.Hour - time.Second)
			fechaFin = &tEnd
		}
	}

	filtros := repository.DenunciaFiltros{
		TipoObjetivo: c.Query("tipo_objetivo"),
		IDObjetivo:   c.Query("id_objetivo"),
		Estado:       c.Query("estado"),
		Search:       c.Query("search"),
		FechaInicio:  fechaInicio,
		FechaFin:     fechaFin,
		Page:         page,
		Limit:        limit,
	}

	denuncias, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.DenunciaListResponse{
		Data:  dto.ToDenunciaDTOList(denuncias),
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// GetByID godoc
// @Summary      Obtener denuncia por ID
// @Description  Devuelve el detalle de una denuncia (solo moderadores y admins)
// @Tags         denuncias
// @Produce      json
// @Param        id  path      string  true  "ID de la denuncia"
// @Success      200 {object}  dto.DenunciaDTO
// @Failure      404 {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/denuncias/{id} [get]
func (h *DenunciaHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	denuncia, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "denuncia no encontrada"})
		return
	}

	c.JSON(http.StatusOK, dto.ToDenunciaDTO(*denuncia))
}

// UpdateEstado godoc
// @Summary      Actualizar estado de una denuncia
// @Description  Permite a un moderador o admin marcar una denuncia como revisada o descartada
// @Tags         denuncias
// @Accept       json
// @Produce      json
// @Param        id    path      string                        true  "ID de la denuncia"
// @Param        body  body      dto.UpdateEstadoDenunciaRequest true  "Nuevo estado"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/denuncias/{id}/estado [put]
func (h *DenunciaHandler) UpdateEstado(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateEstadoDenunciaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idModerador := c.GetString("id_usuario")
	if err := h.useCase.UpdateEstado(c.Request.Context(), id, idModerador, req.Estado); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "estado actualizado correctamente"})
}
