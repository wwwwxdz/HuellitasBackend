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

type ModeracionHandler struct {
	useCase usecase.ModeracionUseCase
}

func NewModeracionHandler(uc usecase.ModeracionUseCase) *ModeracionHandler {
	return &ModeracionHandler{useCase: uc}
}

// EjecutarAccion godoc
// @Summary      Ejecutar acción de moderación
// @Description  Permite a un moderador o admin banear un usuario, restringir acciones específicas (comentario, publicacion, perfil), eliminar una publicación o eliminar un comentario
// @Tags         moderacion
// @Accept       json
// @Produce      json
// @Param        accion  body      dto.AccionModeracionRequest  true  "Datos de la acción"
// @Success      201     {object}  dto.RegistroModeracionDTO
// @Failure      400     {object}  map[string]string
// @Failure      401     {object}  map[string]string
// @Failure      403     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/moderacion/acciones [post]
func (h *ModeracionHandler) EjecutarAccion(c *gin.Context) {
	var req dto.AccionModeracionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idModerador, _ := c.Get("id_usuario")

	resultado, err := h.useCase.EjecutarAccion(c.Request.Context(), idModerador.(string), usecase.EjecutarAccionInput{
		Accion:          req.Accion,
		TipoObjetivo:    req.TipoObjetivo,
		IDObjetivo:      req.IDObjetivo,
		Razon:           req.Razon,
		BaneadoHasta:    req.BaneadoHasta,
		DiasBaneado:     req.DiasBaneado,
		TipoRestriccion: req.TipoRestriccion,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToRegistroModeracionDTO(*resultado))
}

// RevertirAccion godoc
// @Summary      Revertir acción de moderación
// @Description  Revierte una acción de moderación previa (solo aplica a baneos)
// @Tags         moderacion
// @Accept       json
// @Produce      json
// @Param        id   path      string                       true  "ID del registro de moderación"
// @Param        body body      dto.RevertirModeracionRequest true  "Razón de la reversión"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/moderacion/acciones/{id}/revertir [put]
func (h *ModeracionHandler) RevertirAccion(c *gin.Context) {
	id := c.Param("id")

	var req dto.RevertirModeracionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idRevertidor, _ := c.Get("id_usuario")

	if err := h.useCase.RevertirAccion(c.Request.Context(), id, idRevertidor.(string)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "acción revertida correctamente"})
}

// GetAll godoc
// @Summary      Listar registros de moderación
// @Description  Devuelve el historial de acciones de moderación con filtros opcionales
// @Tags         moderacion
// @Produce      json
// @Param        page          query  int     false  "Página (default 1)"
// @Param        limit         query  int     false  "Resultados por página (default 20)"
// @Param        id_moderador  query  string  false  "Filtrar por moderador"
// @Param        accion        query  string  false  "Filtrar por acción"
// @Param        tipo_objetivo query  string  false  "Filtrar por tipo de objetivo"
// @Param        revertido     query  bool    false  "Filtrar por estado de reversión"
// @Success      200  {object}  dto.ModeracionListResponse
// @Failure      401  {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/moderacion/acciones [get]
func (h *ModeracionHandler) GetAll(c *gin.Context) {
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

	filtros := repository.ModeracionFiltros{
		IDModerador:  c.Query("id_moderador"),
		Accion:       c.Query("accion"),
		TipoObjetivo: c.Query("tipo_objetivo"),
		Search:       c.Query("search"),
		FechaInicio:  fechaInicio,
		FechaFin:     fechaFin,
		Page:         page,
		Limit:        limit,
	}

	if revertidoStr := c.Query("revertido"); revertidoStr != "" {
		val := revertidoStr == "true"
		filtros.Revertido = &val
	}

	registros, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ModeracionListResponse{
		Data:  dto.ToRegistroModeracionDTOList(registros),
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// GetByID godoc
// @Summary      Obtener registro de moderación por ID
// @Description  Devuelve el detalle de un registro de moderación
// @Tags         moderacion
// @Produce      json
// @Param        id  path      string  true  "ID del registro"
// @Success      200 {object}  dto.RegistroModeracionDTO
// @Failure      404 {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/moderacion/acciones/{id} [get]
func (h *ModeracionHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	registro, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "registro no encontrado"})
		return
	}

	c.JSON(http.StatusOK, dto.ToRegistroModeracionDTO(*registro))
}

// EliminarAccion godoc
// @Summary      Eliminar registro de moderación
// @Description  Elimina físicamente un registro del audit log de moderación por su ID
// @Tags         moderacion
// @Produce      json
// @Param        id  path      string  true  "ID del registro"
// @Success      200 {object}  map[string]string
// @Failure      400 {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/moderacion/acciones/{id} [delete]
func (h *ModeracionHandler) EliminarAccion(c *gin.Context) {
	id := c.Param("id")

	if err := h.useCase.EliminarAccion(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "registro eliminado correctamente"})
}

