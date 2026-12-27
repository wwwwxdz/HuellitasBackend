package handlers

import (
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ColeccionHandler struct {
	useCase usecase.ColeccionUseCase
}

func NewColeccionHandler(uc usecase.ColeccionUseCase) *ColeccionHandler {
	return &ColeccionHandler{useCase: uc}
}

func (h *ColeccionHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrColeccionNombreInvalido):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrColeccionNombreDuplicado):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrColeccionNoAutorizada):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrColeccionNoEncontrada),
		errors.Is(err, usecase.ErrReporteNoEncontrado),
		errors.Is(err, usecase.ErrGuardadoNoEncontrado):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// CrearColeccion godoc
// @Summary      Crear colección
// @Description  Crea una nueva colección para organizar reportes guardados del usuario autenticado
// @Tags         colecciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      dto.CreateColeccionRequest  true  "Datos de la colección"
// @Success      201   {object}  dto.ColeccionDTO
// @Router       /api/v1/colecciones [post]
func (h *ColeccionHandler) CrearColeccion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateColeccionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.CrearColeccion(c.Request.Context(), idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListarMisColecciones godoc
// @Summary      Listar mis colecciones
// @Description  Obtiene todas las colecciones (públicas y privadas) del usuario autenticado
// @Tags         colecciones
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}  dto.ColeccionDTO
// @Router       /api/v1/colecciones [get]
func (h *ColeccionHandler) ListarMisColecciones(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	res, err := h.useCase.ListarMisColecciones(c.Request.Context(), idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarColeccionesUsuario godoc
// @Summary      Listar colecciones de un usuario
// @Description  Devuelve las colecciones públicas de un usuario, o todas si el solicitante es el propietario
// @Tags         colecciones
// @Produce      json
// @Param        id   path   string  true  "ID del usuario"
// @Success      200  {array}  dto.ColeccionDTO
// @Router       /api/v1/usuarios/{id}/colecciones [get]
func (h *ColeccionHandler) ListarColeccionesUsuario(c *gin.Context) {
	idObjetivo := c.Param("id")
	if _, err := uuid.Parse(idObjetivo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de usuario inválido"})
		return
	}
	idSolicitante := c.GetString("id_usuario")

	res, err := h.useCase.ListarColeccionesUsuario(c.Request.Context(), idSolicitante, idObjetivo)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ObtenerColeccion godoc
// @Summary      Obtener colección por ID
// @Description  Devuelve los detalles de una colección (si es privada solo el dueño puede verla)
// @Tags         colecciones
// @Produce      json
// @Param        id   path      string  true  "ID de la colección"
// @Success      200  {object}  dto.ColeccionDTO
// @Router       /api/v1/colecciones/{id} [get]
func (h *ColeccionHandler) ObtenerColeccion(c *gin.Context) {
	idColeccion := c.Param("id")
	if _, err := uuid.Parse(idColeccion); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de colección inválido"})
		return
	}
	idSolicitante := c.GetString("id_usuario")

	res, err := h.useCase.ObtenerColeccion(c.Request.Context(), idSolicitante, idColeccion)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ActualizarColeccion godoc
// @Summary      Actualizar colección
// @Description  Modifica el nombre, descripción o privacidad de una colección propia
// @Tags         colecciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string                      true  "ID de la colección"
// @Param        body  body      dto.UpdateColeccionRequest  true  "Campos a actualizar"
// @Success      200   {object}  dto.ColeccionDTO
// @Router       /api/v1/colecciones/{id} [put]
func (h *ColeccionHandler) ActualizarColeccion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idColeccion := c.Param("id")
	if _, err := uuid.Parse(idColeccion); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de colección inválido"})
		return
	}

	var req dto.UpdateColeccionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.ActualizarColeccion(c.Request.Context(), idUsuario, idColeccion, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// EliminarColeccion godoc
// @Summary      Eliminar colección
// @Description  Elimina una colección propia. Los reportes guardados en ella no se eliminan, quedan sin colección.
// @Tags         colecciones
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID de la colección"
// @Success      200  {object}  map[string]string
// @Router       /api/v1/colecciones/{id} [delete]
func (h *ColeccionHandler) EliminarColeccion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idColeccion := c.Param("id")
	if _, err := uuid.Parse(idColeccion); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de colección inválido"})
		return
	}

	if err := h.useCase.EliminarColeccion(c.Request.Context(), idUsuario, idColeccion); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "colección eliminada"})
}

// ListarGuardadosColeccion godoc
// @Summary      Listar reportes guardados de una colección
// @Description  Devuelve los reportes guardados dentro de una colección propia o pública de otro usuario
// @Tags         colecciones
// @Produce      json
// @Param        id     path   string  true   "ID de la colección (UUID)"
// @Param        page   query  int     false  "Página (default 1)"
// @Param        limit  query  int     false  "Límite por página (default 20, max 100)"
// @Param        view   query  string  false  "Formato de respuesta: omitir para simplificado o 'card' (GuardadoReporteCardDTO)"
// @Success      200    {object}  map[string]interface{}
// @Failure      403    {object}  map[string]string
// @Failure      404    {object}  map[string]string
// @Router       /api/v1/colecciones/{id}/guardados [get]
func (h *ColeccionHandler) ListarGuardadosColeccion(c *gin.Context) {
	idSolicitante := c.GetString("id_usuario")
	idColeccion := c.Param("id")
	if _, err := uuid.Parse(idColeccion); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de colección inválido"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, total, err := h.useCase.ListarGuardadosColeccion(c.Request.Context(), idSolicitante, idColeccion, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	var data interface{} = items
	if c.Query("view") == "card" {
		data = dto.ToGuardadoReporteCardDTOListFromSimplificado(items)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     data,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}

// GuardarReporte godoc
// @Summary      Guardar reporte
// @Description  Guarda un reporte en marcadores, opcionalmente asignado a una colección
// @Tags         guardados
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string                     true   "ID del reporte"
// @Param        body  body      dto.GuardarReporteRequest  false  "Colección opcional"
// @Success      200   {object}  dto.EstadoGuardadoDTO
// @Router       /api/v1/reportes/{id}/guardar [post]
func (h *ColeccionHandler) GuardarReporte(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	var req dto.GuardarReporteRequest
	// Permitir cuerpo vacío si se guarda sin colección
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	res, err := h.useCase.GuardarReporte(c.Request.Context(), idUsuario, idReporte, req.IDColeccion)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// MoverGuardado godoc
// @Summary      Mover reporte guardado de colección
// @Description  Asigna un reporte ya guardado a otra colección, o lo deja sin colección enviando id_coleccion: null
// @Tags         guardados
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      string                    true  "ID del reporte"
// @Param        body  body      dto.MoverGuardadoRequest  true  "Colección destino"
// @Success      200   {object}  dto.EstadoGuardadoDTO
// @Router       /api/v1/reportes/{id}/guardar [put]
func (h *ColeccionHandler) MoverGuardado(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	var req dto.MoverGuardadoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.MoverGuardado(c.Request.Context(), idUsuario, idReporte, req.IDColeccion)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// QuitarGuardado godoc
// @Summary      Quitar reporte de guardados
// @Description  Elimina un reporte de los guardados del usuario autenticado
// @Tags         guardados
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  dto.EstadoGuardadoDTO
// @Router       /api/v1/reportes/{id}/guardar [delete]
func (h *ColeccionHandler) QuitarGuardado(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	if err := h.useCase.QuitarGuardado(c.Request.Context(), idUsuario, idReporte); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.EstadoGuardadoDTO{Guardado: false})
}

// EstadoGuardado godoc
// @Summary      Estado de guardado de un reporte
// @Description  Indica si el usuario autenticado guardó el reporte y a qué colección pertenece
// @Tags         guardados
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  dto.EstadoGuardadoDTO
// @Router       /api/v1/reportes/{id}/guardar [get]
func (h *ColeccionHandler) EstadoGuardado(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}
	idUsuario := c.GetString("id_usuario")

	res, err := h.useCase.EstadoGuardado(c.Request.Context(), idUsuario, idReporte)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarGuardados godoc
// @Summary      Listar mis reportes guardados
// @Description  Lista los reportes guardados del usuario autenticado. Permite filtrar por colección o solo sin colección.
// @Tags         guardados
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id_coleccion   query  string  false  "Filtrar por ID de colección"
// @Param        sin_coleccion  query  bool    false  "Si es true, devuelve solo guardados sin colección"
// @Param        page           query  int     false  "Página (default 1)"
// @Param        limit          query  int     false  "Límite por página (default 20)"
// @Param        view           query  string  false  "Formato de respuesta: omitir para simplificado o 'card' (GuardadoReporteCardDTO)"
// @Success      200            {object}  map[string]interface{}
// @Router       /api/v1/guardados [get]
func (h *ColeccionHandler) ListarGuardados(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var idColeccionPtr *string
	if idCol := c.Query("id_coleccion"); idCol != "" {
		if _, err := uuid.Parse(idCol); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id_coleccion inválido"})
			return
		}
		idColeccionPtr = &idCol
	}
	soloSinColeccion := c.Query("sin_coleccion") == "true"
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, total, err := h.useCase.ListarGuardados(c.Request.Context(), idUsuario, idColeccionPtr, soloSinColeccion, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	var data interface{} = items
	if c.Query("view") == "card" {
		data = dto.ToGuardadoReporteCardDTOListFromSimplificado(items)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     data,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}
