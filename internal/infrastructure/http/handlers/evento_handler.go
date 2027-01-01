package handlers

import (
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EventoHandler struct {
	useCase usecase.EventoUseCase
}

func NewEventoHandler(uc usecase.EventoUseCase) *EventoHandler {
	return &EventoHandler{useCase: uc}
}

func (h *EventoHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrEventoDatosInvalidos):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrEventoNoAutorizado),
		errors.Is(err, usecase.ErrEventoOrgNoAprobada):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrEventoNoEncontrado),
		errors.Is(err, usecase.ErrOrgNoEncontrada):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// CrearEvento godoc
// @Summary      Publicar evento o campaña de una organización aliada
// @Description  Valida que el usuario sea miembro autorizado (owner/admin/editor) y que la organización esté aprobada
// @Tags         eventos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                               true  "ID de la organización"
// @Param        body  body  dto.CreateEventoOrganizacionRequest  true  "Datos del evento"
// @Success      201   {object}  dto.EventoOrganizacionDTO
// @Router       /api/v1/organizaciones/{id}/eventos [post]
func (h *EventoHandler) CrearEvento(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	var req dto.CreateEventoOrganizacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.CrearEvento(c.Request.Context(), idOrg, idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListarEventos godoc
// @Summary      Listar eventos y campañas públicas
// @Tags         eventos
// @Produce      json
// @Param        tipo            query  string  false  "esterilizacion | vacunacion | caritativo | adopcion | otro"
// @Param        ubicacion       query  string  false  "Ciudad, distrito, título o nombre de organización"
// @Param        id_organizacion query  string  false  "Filtrar por organización"
// @Param        solo_proximos   query  bool    false  "Por defecto true"
// @Param        incluir_todos   query  bool    false  "Solo para miembros de id_organizacion"
// @Param        page            query  int     false  "Página"
// @Param        limit           query  int     false  "Límite"
// @Success      200  {object}  dto.EventosPaginatedDTO
// @Router       /api/v1/eventos [get]
func (h *EventoHandler) ListarEventos(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	soloProximos := c.DefaultQuery("solo_proximos", "true") != "false"
	incluirTodos := c.Query("incluir_todos") == "true"

	idOrg := c.Query("id_organizacion")
	if idOrg != "" {
		if _, err := uuid.Parse(idOrg); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id_organizacion inválido"})
			return
		}
	}

	res, err := h.useCase.ListarEventos(c.Request.Context(), repository.EventoFilter{
		IDOrganizacion: idOrg,
		Tipo:           c.Query("tipo"),
		Ubicacion:      c.Query("ubicacion"),
		SoloProximos:   soloProximos,
		IncluirTodos:   incluirTodos,
		Page:           page,
		Limit:          limit,
	}, c.GetString("id_usuario"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ObtenerPorID godoc
// @Summary      Detalle de evento
// @Tags         eventos
// @Produce      json
// @Param        id  path  string  true  "ID del evento"
// @Success      200  {object}  dto.EventoOrganizacionDTO
// @Router       /api/v1/eventos/{id} [get]
func (h *EventoHandler) ObtenerPorID(c *gin.Context) {
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	res, err := h.useCase.ObtenerPorID(c.Request.Context(), idEvento, c.GetString("id_usuario"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ActualizarEvento godoc
// @Summary      Actualizar o cambiar estado de un evento
// @Tags         eventos
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                               true  "ID del evento"
// @Param        body  body  dto.UpdateEventoOrganizacionRequest  true  "Campos a actualizar"
// @Success      200   {object}  dto.EventoOrganizacionDTO
// @Router       /api/v1/eventos/{id} [patch]
func (h *EventoHandler) ActualizarEvento(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	var req dto.UpdateEventoOrganizacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.ActualizarEvento(c.Request.Context(), idEvento, idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// EliminarEvento godoc
// @Summary      Eliminar evento (soft delete)
// @Tags         eventos
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "ID del evento"
// @Success      204
// @Router       /api/v1/eventos/{id} [delete]
func (h *EventoHandler) EliminarEvento(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	if err := h.useCase.EliminarEvento(c.Request.Context(), idEvento, idUsuario); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ObtenerHistorial godoc
// @Summary      Historial de cambios de un evento
// @Description  Devuelve el registro de cambios campo por campo del evento (público para eventos publicados, con detalle de usuario solo para miembros/staff)
// @Tags         eventos
// @Produce      json
// @Param        id  path  string  true  "ID del evento"
// @Success      200  {array}  dto.HistorialEventoDTO
// @Router       /api/v1/eventos/{id}/historial [get]
func (h *EventoHandler) ObtenerHistorial(c *gin.Context) {
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	res, err := h.useCase.ObtenerHistorial(c.Request.Context(), idEvento, c.GetString("id_usuario"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarAdmin godoc
// @Summary      Bandeja administrativa de eventos
// @Tags         admin
// @Produce      json
// @Security     ApiKeyAuth
// @Param        estado             query  string  false  "publicado | finalizado | cancelado | borrador | eliminado"
// @Param        tipo               query  string  false  "esterilizacion | vacunacion | caritativo | adopcion | otro"
// @Param        q                  query  string  false  "Búsqueda por título, distrito u organización"
// @Param        incluir_eliminados query  bool    false  "Incluir eventos eliminados"
// @Param        page               query  int     false  "Página"
// @Param        limit              query  int     false  "Límite"
// @Success      200  {object}  dto.EventosPaginatedDTO
// @Router       /api/v1/admin/eventos [get]
func (h *EventoHandler) ListarAdmin(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	incluirEliminados := c.Query("incluir_eliminados") == "true"

	res, err := h.useCase.ListarAdmin(c.Request.Context(), repository.EventoAdminFilter{
		Estado:            c.Query("estado"),
		Tipo:              c.Query("tipo"),
		Busqueda:          c.Query("q"),
		IncluirEliminados: incluirEliminados,
		Page:              page,
		Limit:             limit,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// AdminActualizarEstado godoc
// @Summary      Cambiar estado de evento por moderación
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                                true  "ID del evento"
// @Param        body  body  dto.AdminUpdateEventoEstadoRequest    true  "Nuevo estado y motivo"
// @Success      200   {object}  dto.EventoOrganizacionDTO
// @Router       /api/v1/admin/eventos/{id}/estado [patch]
func (h *EventoHandler) AdminActualizarEstado(c *gin.Context) {
	idModerador := c.GetString("id_usuario")
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	var req dto.AdminUpdateEventoEstadoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.AdminActualizarEstado(c.Request.Context(), idEvento, idModerador, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// AdminEliminar godoc
// @Summary      Eliminar evento por moderación (soft delete con historial)
// @Tags         admin
// @Security     ApiKeyAuth
// @Param        id      path   string  true   "ID del evento"
// @Param        motivo  query  string  false  "Motivo de eliminación"
// @Success      204
// @Router       /api/v1/admin/eventos/{id} [delete]
func (h *EventoHandler) AdminEliminar(c *gin.Context) {
	idModerador := c.GetString("id_usuario")
	idEvento := c.Param("id")
	if _, err := uuid.Parse(idEvento); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de evento inválido"})
		return
	}

	if err := h.useCase.AdminEliminarEvento(c.Request.Context(), idEvento, idModerador, c.Query("motivo")); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
