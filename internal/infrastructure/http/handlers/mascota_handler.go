package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"net/http"
	"strconv"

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

	// Obtener ID del usuario autenticado (JWT)
	idUsuarioAuth, _ := c.Get("id_usuario")

	// Mapear DTO a Entidad
	reporte := entity.ReporteMascota{
		IDUsuario:                 idUsuarioAuth.(string),
		Tipo:                      req.Tipo,
		Estado:                    req.Estado,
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
		Radio:                     req.Radio,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
		Ubicacion:                 req.Ubicacion,
		Departamento:              req.Departamento,
		Provincia:                 req.Provincia,
		Distrito:                  req.Distrito,
	}

	reporte.Imagenes = make([]entity.ImagenMascota, len(req.Imagenes))
	for i, url := range req.Imagenes {
		reporte.Imagenes[i] = entity.ImagenMascota{
			URL:         url,
			EsPrincipal: i == 0,
		}
	}

	if err := h.useCase.Create(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Recargar el reporte para traer todas las relaciones (Usuario, Imagenes, etc.)
	// y devolver la misma estructura que GetByID
	reporteRecargado, err := h.useCase.GetByID(c.Request.Context(), reporte.IDReporteMascota)
	if err == nil {
		c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(*reporteRecargado))
		return
	}
	
	// Si falla la recarga, devolvemos lo que tenemos
	c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(reporte))
}

// GetAll godoc
// @Summary      Listar reportes de mascotas
// @Description  Obtiene una lista de reportes con filtros opcionales
// @Tags         reportes
// @Produce      json
// @Param        search     query     string  false  "Buscar por nombre"
// @Param        estado     query     int     false  "Filtrar por estado (1=encontrado 2=perdido 3=avistado 4=reunido)"
// @Param        ubicacion  query     string  false  "Filtrar por ubicación"
// @Param        start_date query     string  false  "Fecha inicio (YYYY-MM-DD)"
// @Param        end_date   query     string  false  "Fecha fin (YYYY-MM-DD)"
// @Param        lat        query     float64 false  "Latitud del centro para búsqueda por radio"
// @Param        lng        query     float64 false  "Longitud del centro para búsqueda por radio"
// @Param        radio      query     float64 false  "Radio en kilómetros para búsqueda"
// @Success      200        {array}   dto.ReporteMascotaSimplificadoDTO
// @Failure      500        {object}  map[string]string
// @Router       /api/v1/reportes/ [get]
func (h *ReporteMascotaHandler) GetAll(c *gin.Context) {
	estado, _ := strconv.Atoi(c.Query("estado"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng"), 64)
	radio, _ := strconv.ParseFloat(c.Query("radio"), 64)

	idUsuarioActual := c.Query("id_usuario_actual")
	if idUsuarioActual == "" {
		if val, exists := c.Get("id_usuario"); exists {
			idUsuarioActual, _ = val.(string)
		}
	}

	filtros := repository.ReporteFiltros{
		Search:          c.Query("search"),
		Estado:          estado,
		Ubicacion:       c.Query("ubicacion"),
		Departamento:    c.Query("departamento"),
		Provincia:       c.Query("provincia"),
		Distrito:        c.Query("distrito"),
		Tipo:            c.Query("tipo"),
		IDUsuario:       c.Query("id_usuario"),
		IDUsuarioActual: idUsuarioActual,
		StartDate:       c.Query("start_date"),
		EndDate:         c.Query("end_date"),
		Latitud:         lat,
		Longitud:        lng,
		Radio:           radio,
		Page:            page,
		Limit:           limit,
	}

	reportes, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        dto.ToReporteMascotaSimplificadoDTOList(reportes),
		"total":       total,
		"page":        page,
		"limit":       limit,
		"has_more":    int64(page*limit) < total,
	})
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

	// Obtener ID y Rol del usuario autenticado
	idUsuario, _ := c.Get("id_usuario")
	rol, _ := c.Get("rol")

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
		Radio:                     req.Radio,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
		Ubicacion:                 req.Ubicacion,
		Departamento:              req.Departamento,
		Provincia:                 req.Provincia,
		Distrito:                  req.Distrito,
	}
	if req.EstaArchivado != nil {
		reporte.EstaArchivado = *req.EstaArchivado
	}

	reporte.Imagenes = make([]entity.ImagenMascota, len(req.Imagenes))
	for i, url := range req.Imagenes {
		reporte.Imagenes[i] = entity.ImagenMascota{
			URL:         url,
			EsPrincipal: i == 0,
		}
	}

	if err := h.useCase.Update(c.Request.Context(), &reporte, idUsuario.(string), rol.(string)); err != nil {
		if err.Error() == "no tienes permiso para editar este reporte" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Recargar con todas las relaciones igual que el Create
	reporteRecargado, err := h.useCase.GetByID(c.Request.Context(), id)
	if err == nil {
		c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(*reporteRecargado))
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(reporte))
}

// GetByUsuario godoc
// @Summary      Reportes de un usuario
// @Description  Lista todos los reportes creados por un usuario
// @Tags         reportes
// @Produce      json
// @Param        id  path  string  true  "ID del usuario"
// @Success      200 {array} dto.ReporteMascotaSimplificadoDTO
// @Router       /api/v1/usuarios/{id}/reportes [get]
func (h *ReporteMascotaHandler) GetByUsuario(c *gin.Context) {
	idUsuario := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	// Tomar id_usuario_actual del JWT si está disponible, o del query param como fallback
	idUsuarioActual := c.Query("id_usuario_actual")
	if idUsuarioActual == "" {
		if val, exists := c.Get("id_usuario"); exists {
			idUsuarioActual, _ = val.(string)
		}
	}

	filtros := repository.ReporteFiltros{
		IDUsuario:       idUsuario,
		IDUsuarioActual: idUsuarioActual,
		Page:            page,
		Limit:           limit,
	}

	reportes, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     dto.ToReporteMascotaSimplificadoDTOList(reportes),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}
// GetStats godoc
// @Summary      Obtener estadísticas de reportes
// @Description  Obtiene el conteo total, perdidos, encontrados, avistados y reunidos
// @Tags         reportes
// @Produce      json
// @Success      200  {object}  map[string]int64
// @Router       /api/v1/reportes/stats [get]
func (h *ReporteMascotaHandler) GetStats(c *gin.Context) {
	stats, err := h.useCase.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":       stats.Total,
		"perdidos":    stats.Perdidos,
		"encontrados": stats.Encontrados,
		"avistados":   stats.Avistados,
		"reunidos":    stats.Reunidos,
	})
}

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

	// Obtener ID y Rol del usuario autenticado
	idUsuario, _ := c.Get("id_usuario")
	rol, _ := c.Get("rol")

	if err := h.useCase.Delete(c.Request.Context(), id, idUsuario.(string), rol.(string)); err != nil {
		if err.Error() == "no tienes permiso para eliminar este reporte" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reporte eliminado correctamente"})
}

// GetHistorial godoc
// @Summary      Obtener historial de cambios de un reporte
// @Description  Lista todos los cambios realizados en un reporte
// @Tags         reportes
// @Produce      json
// @Param        id     path      string  true   "ID del reporte"
// @Param        page   query     int     false  "Página (default 1)"
// @Param        limit  query     int     false  "Límite por página (default 20)"
// @Success      200    {object}  map[string]interface{}
// @Failure      404    {object}  map[string]string
// @Router       /api/v1/reportes/{id}/historial [get]
func (h *ReporteMascotaHandler) GetHistorial(c *gin.Context) {
	id := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	historiales, total, err := h.useCase.GetHistorial(c.Request.Context(), id, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     historiales,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}
