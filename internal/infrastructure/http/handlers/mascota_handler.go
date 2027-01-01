package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var condicionesEncontradoPermitidas = map[string]struct{}{
	"deambulando":     {},
	"abandonado":      {},
	"en_riesgo":       {},
	"no_identificado": {},
	"fallecido":       {},
}

// sanitizarCondicionEncontrado valida y normaliza caracteristicas.condicion_encontrado.
// Solo se permite cuando estado == 1 (encontrado); en otros estados se elimina antes de guardar.
func sanitizarCondicionEncontrado(caracteristicas map[string]interface{}, estado int) (json.RawMessage, error) {
	if caracteristicas == nil {
		return json.Marshal(caracteristicas)
	}

	raw, exists := caracteristicas["condicion_encontrado"]
	if exists {
		if estado != 1 {
			delete(caracteristicas, "condicion_encontrado")
		} else {
			valor, ok := raw.(string)
			if !ok {
				return nil, fmt.Errorf("caracteristicas.condicion_encontrado debe ser un texto válido: deambulando, abandonado, en_riesgo, no_identificado o fallecido")
			}
			slug := strings.TrimSpace(valor)
			if slug == "" {
				delete(caracteristicas, "condicion_encontrado")
			} else if _, valido := condicionesEncontradoPermitidas[slug]; !valido {
				return nil, fmt.Errorf("valor inválido para caracteristicas.condicion_encontrado (%q). Valores permitidos: deambulando, abandonado, en_riesgo, no_identificado, fallecido", slug)
			} else {
				caracteristicas["condicion_encontrado"] = slug
			}
		}
	}

	return json.Marshal(caracteristicas)
}

type ReporteMascotaHandler struct {
	useCase usecase.ReporteMascotaUseCase
}

func NewReporteMascotaHandler(uc usecase.ReporteMascotaUseCase) *ReporteMascotaHandler {
	return &ReporteMascotaHandler{useCase: uc}
}

// Create godoc
func (h *ReporteMascotaHandler) Create(c *gin.Context) {
	var req dto.CreateReporteMascotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idUsuarioAuth, _ := c.Get("id_usuario")

	direccionFinal := req.Direccion
	if direccionFinal == "" {
		direccionFinal = req.Ubicacion
	}

	var idReporteReq string
	if req.IDReporteMascota != nil {
		idReporteReq = *req.IDReporteMascota
	}

	reporte := entity.ReporteMascota{
		IDReporteMascota:          idReporteReq,
		IDUsuario:                 idUsuarioAuth.(string),
		IDEspecie:                 req.IDEspecie,
		Estado:                    req.Estado,
		IDRaza:                    req.IDRaza,
		IDTamanio:                 req.IDTamanio,
		IDPelaje:                  req.IDPelaje,
		Nombre:                    req.Nombre,
		Descripcion:               req.Descripcion,
		Radio:                     req.Radio,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
		Direccion:                 direccionFinal,
		Departamento:              req.Departamento,
		Provincia:                 req.Provincia,
		Distrito:                  req.Distrito,
		Collar:                    req.Collar,
		CollarColor:               req.CollarColor,
		Recompensa:                req.Recompensa,
		MontoRecompensa:           req.MontoRecompensa,
	}

	if activeOrg := entity.ActiveOrganizacionFromContext(c.Request.Context()); activeOrg != nil {
		orgID := activeOrg.IDOrganizacion
		reporte.IDOrganizacion = &orgID
	}

	if req.Latitud != 0 && req.Longitud != 0 {
		reporte.Ubicacion = &entity.Point{Lat: req.Latitud, Lng: req.Longitud}
	}

	cfData, err := sanitizarCondicionEncontrado(req.Caracteristicas, req.Estado)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reporte.Caracteristicas = cfData

	reporte.Imagenes = make([]entity.ImagenMascota, len(req.Imagenes))
	for i, url := range req.Imagenes {
		reporte.Imagenes[i] = entity.ImagenMascota{
			URL:         url,
			EsPrincipal: i == 0,
		}
	}

	if err := h.useCase.Create(c.Request.Context(), &reporte); err != nil {
		if strings.Contains(err.Error(), "debes verificar tu cuenta") {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	reporteRecargado, err := h.useCase.GetByID(c.Request.Context(), reporte.IDReporteMascota)
	if err == nil {
		c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(*reporteRecargado))
		return
	}
	
	c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(reporte))
}

// GetAll godoc
// @Summary      Listar reportes
// @Description  Obtiene una lista paginada de reportes de mascotas con filtros
// @Tags         reportes
// @Produce      json
// @Param        estado  query     int     false  "Estado del reporte"
// @Param        search  query     string  false  "Búsqueda por nombre"
// @Param        view    query     string  false  "Formato de respuesta: omitir para simplificado, 'card' (ReporteMascotaCardDTO) o 'feed' (ReporteMascotaFeedDTO)"
// @Success      200     {object}  map[string]interface{}
// @Router       /reportes [get]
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

	orderBy := c.DefaultQuery("order", "desc")
	if orderBy != "asc" && orderBy != "desc" {
		orderBy = "desc"
	}

	filtros := repository.ReporteFiltros{
		Search:          c.Query("search"),
		Estado:          estado,
		Ubicacion:       c.Query("ubicacion"),
		Departamento:    c.Query("departamento"),
		Provincia:       c.Query("provincia"),
		Distrito:        c.Query("distrito"),
		IDEspecie:       c.Query("id_especie"),
		IDRaza:          c.Query("id_raza"),
		IDUsuario:       c.Query("id_usuario"),
		IDOrganizacion:  c.Query("id_organizacion"),
		IDUsuarioActual: idUsuarioActual,
		StartDate:       c.Query("start_date"),
		EndDate:         c.Query("end_date"),
		Latitud:         lat,
		Longitud:        lng,
		Radio:           radio,
		OrderBy:         orderBy,
		IDUsuarioLike:   c.Query("id_usuario_like"),
		Page:            page,
		Limit:           limit,
	}

	reportes, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var data interface{}
	switch c.Query("view") {
	case "card":
		data = dto.ToReporteMascotaCardDTOList(reportes)
	case "feed":
		data = dto.ToReporteMascotaFeedDTOList(reportes)
	default:
		data = dto.ToReporteMascotaSimplificadoDTOList(reportes)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        data,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"has_more":    int64(page*limit) < total,
	})
}

// GetByID godoc
// @Summary      Obtener detalle de reporte
// @Description  Obtiene la información completa de un reporte por su ID, incluyendo especie y raza
// @Tags         reportes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  dto.ReporteMascotaDTO
// @Router       /reportes/{id} [get]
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
// @Summary      Actualizar reporte
// @Description  Modifica los datos de un reporte existente (Solo autor o Staff). Si estado = 1 (encontrado), acepta caracteristicas.condicion_encontrado con valores: deambulando, abandonado, en_riesgo, no_identificado, fallecido. Si estado != 1, se elimina/ignora condicion_encontrado.
// @Tags         reportes
// @Accept       json
// @Produce      json
// @Param        id    path      string                     true  "ID del reporte"
// @Param        datos body      dto.UpdateReporteMascotaRequest  true  "Nuevos datos"
// @Success      200   {object}  dto.ReporteMascotaDTO
// @Router       /reportes/{id} [put]
func (h *ReporteMascotaHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateReporteMascotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idUsuario, _ := c.Get("id_usuario")
	rol, _ := c.Get("rol")

	direccionFinal := req.Direccion
	if direccionFinal == "" {
		direccionFinal = req.Ubicacion
	}

	reporte := entity.ReporteMascota{
		IDReporteMascota:          id,
		IDUsuario:                 req.IDUsuario,
		IDEspecie:                 req.IDEspecie,
		IDRaza:                    req.IDRaza,
		IDTamanio:                 req.IDTamanio,
		IDPelaje:                  req.IDPelaje,
		Nombre:                    req.Nombre,
		Descripcion:               req.Descripcion,
		Estado:                    req.Estado,
		Radio:                     req.Radio,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
		Direccion:                 direccionFinal,
		Departamento:              req.Departamento,
		Provincia:                 req.Provincia,
		Distrito:                  req.Distrito,
		Collar:                    req.Collar,
		CollarColor:               req.CollarColor,
		Recompensa:                req.Recompensa,
		MontoRecompensa:           req.MontoRecompensa,
	}

	if activeOrg := entity.ActiveOrganizacionFromContext(c.Request.Context()); activeOrg != nil {
		orgID := activeOrg.IDOrganizacion
		reporte.IDOrganizacion = &orgID
	}

	if req.Latitud != 0 && req.Longitud != 0 {
		reporte.Ubicacion = &entity.Point{Lat: req.Latitud, Lng: req.Longitud}
	}

	cfUpdate, err := sanitizarCondicionEncontrado(req.Caracteristicas, req.Estado)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reporte.Caracteristicas = cfUpdate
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

	reporteRecargado, err := h.useCase.GetByID(c.Request.Context(), id)
	if err == nil {
		c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(*reporteRecargado))
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(reporte))
}

// GetByUsuario godoc
// @Summary      Reportes creados por un usuario
// @Description  Lista los reportes publicados por un usuario específico con soporte de formato ligero (?view=card o ?view=feed)
// @Tags         reportes
// @Produce      json
// @Param        id      path      string  true   "ID del usuario"
// @Param        page    query     int     false  "Número de página"
// @Param        limit   query     int     false  "Límite por página"
// @Param        view    query     string  false  "Formato de respuesta: omitir para simplificado, 'card' (ReporteMascotaCardDTO) o 'feed' (ReporteMascotaFeedDTO)"
// @Success      200     {object}  map[string]interface{}
// @Router       /usuarios/{id}/reportes [get]
func (h *ReporteMascotaHandler) GetByUsuario(c *gin.Context) {
	idUsuario := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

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

	var data interface{}
	switch c.Query("view") {
	case "card":
		data = dto.ToReporteMascotaCardDTOList(reportes)
	case "feed":
		data = dto.ToReporteMascotaFeedDTOList(reportes)
	default:
		data = dto.ToReporteMascotaSimplificadoDTOList(reportes)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     data,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}

// GetByOrganizacion godoc
// @Summary      Reportes y adopciones publicados por una organización aliada
// @Description  Lista los reportes/adopciones publicados actuando como una organización específica (?estado=5&view=card|feed)
// @Tags         organizaciones
// @Produce      json
// @Param        id      path      string  true   "ID de la organización"
// @Param        estado  query     int     false  "Estado del reporte (ej. 5 para adopciones)"
// @Param        page    query     int     false  "Número de página"
// @Param        limit   query     int     false  "Límite por página"
// @Param        view    query     string  false  "Formato de respuesta: card | feed"
// @Success      200     {object}  map[string]interface{}
// @Router       /api/v1/organizaciones/{id}/reportes [get]
func (h *ReporteMascotaHandler) GetByOrganizacion(c *gin.Context) {
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}
	estado, _ := strconv.Atoi(c.Query("estado"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	idUsuarioActual := c.Query("id_usuario_actual")
	if idUsuarioActual == "" {
		if val, exists := c.Get("id_usuario"); exists {
			idUsuarioActual, _ = val.(string)
		}
	}

	filtros := repository.ReporteFiltros{
		IDOrganizacion:  idOrg,
		Estado:          estado,
		IDUsuarioActual: idUsuarioActual,
		Page:            page,
		Limit:           limit,
	}

	reportes, total, err := h.useCase.GetAll(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var data interface{}
	switch c.Query("view") {
	case "card":
		data = dto.ToReporteMascotaCardDTOList(reportes)
	case "feed":
		data = dto.ToReporteMascotaFeedDTOList(reportes)
	default:
		data = dto.ToReporteMascotaSimplificadoDTOList(reportes)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     data,
		"total":    total,
		"page":     page,
		"limit":    limit,
		"has_more": int64(page*limit) < total,
	})
}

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
		"adopciones":  stats.Adopciones,
	})
}

func (h *ReporteMascotaHandler) GetAdminStats(c *gin.Context) {
	stats, err := h.useCase.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *ReporteMascotaHandler) GetRanking(c *gin.Context) {
	metrica := c.DefaultQuery("metrica", "vistas")
	periodo := c.DefaultQuery("periodo", "7d")
	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	ranking, err := h.useCase.GetRanking(c.Request.Context(), metrica, periodo, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"metrica": metrica,
		"periodo": periodo,
		"data":    ranking,
	})
}

func (h *ReporteMascotaHandler) RegistrarVista(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte requerido"})
		return
	}

	totalVistas, err := h.useCase.RegistrarVista(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id_reporte_mascota": id,
		"total_vistas":       totalVistas,
	})
}

func (h *ReporteMascotaHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	idUsuario, _ := c.Get("id_usuario")
	rol, _ := c.Get("rol")
	permanent := c.Query("permanent") == "true"

	idUsuarioStr, _ := idUsuario.(string)
	rolStr, _ := rol.(string)

	if err := h.useCase.Delete(c.Request.Context(), id, idUsuarioStr, rolStr, permanent); err != nil {
		if err.Error() == "no tienes permiso para eliminar este reporte" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	msg := "Reporte movido a la papelera correctamente"
	if permanent {
		msg = "Reporte eliminado definitivamente de la base de datos"
	}
	c.JSON(http.StatusOK, gin.H{"message": msg, "permanent": permanent})
}

func (h *ReporteMascotaHandler) DeleteBulk(c *gin.Context) {
	var req struct {
		IDs       []string `json:"ids"`
		Permanent bool     `json:"permanent"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permanent := req.Permanent || c.Query("permanent") == "true"

	idUsuario, _ := c.Get("id_usuario")
	rol, _ := c.Get("rol")

	idUsuarioStr, _ := idUsuario.(string)
	rolStr, _ := rol.(string)

	if err := h.useCase.DeleteBulk(c.Request.Context(), req.IDs, idUsuarioStr, rolStr, permanent); err != nil {
		if err.Error() == "no tienes permiso para eliminar uno de los reportes seleccionados" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	msg := "Reportes movidos a la papelera correctamente"
	if permanent {
		msg = "Reportes eliminados definitivamente de la base de datos"
	}
	c.JSON(http.StatusOK, gin.H{"message": msg, "permanent": permanent})
}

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
func (h *ReporteMascotaHandler) GetMapPoints(c *gin.Context) {
	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng"), 64)
	radio, _ := strconv.ParseFloat(c.Query("radio"), 64)
	estado, _ := strconv.Atoi(c.Query("estado"))

	filtros := repository.ReporteFiltros{
		Latitud:   lat,
		Longitud:  lng,
		Radio:     radio,
		Estado:    estado,
		IDEspecie: c.Query("id_especie"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	}

	reportes, err := h.useCase.GetMapPoints(c.Request.Context(), filtros)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": dto.ToReporteMascotaPuntoMapaDTOList(reportes),
	})
}

func (h *ReporteMascotaHandler) Compartir(c *gin.Context) {
	idReporte := c.Param("id")
	idUsuarioAuth, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autorizado"})
		return
	}

	if err := h.useCase.Compartir(c.Request.Context(), idUsuarioAuth.(string), idReporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reporte compartido correctamente"})
}

func (h *ReporteMascotaHandler) Descompartir(c *gin.Context) {
	idReporte := c.Param("id")
	idUsuarioAuth, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autorizado"})
		return
	}

	if err := h.useCase.Descompartir(c.Request.Context(), idUsuarioAuth.(string), idReporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Compartido eliminado correctamente"})
}

// CompartidosPorUsuario godoc
// @Summary      Reportes compartidos por un usuario
// @Description  Lista los reportes compartidos (reposts) por un usuario. Soporta ?view=feed para formato ligero.
// @Tags         reportes
// @Produce      json
// @Security     BearerAuth
// @Param        id    path   string  true   "ID del usuario (UUID)"
// @Param        view  query  string  false  "Formato de respuesta: omitir o 'feed' (CompartidoReporteFeedItemDTO)"
// @Success      200   {array}  dto.CompartidoReporteFeedItemDTO
// @Router       /usuarios/{id}/compartidos [get]
func (h *ReporteMascotaHandler) CompartidosPorUsuario(c *gin.Context) {
	idUsuario := c.Param("id")

	compartidos, err := h.useCase.GetCompartidosPorUsuario(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if c.Query("view") == "feed" {
		c.JSON(http.StatusOK, dto.ToCompartidoReporteFeedItemDTOList(compartidos))
		return
	}
	c.JSON(http.StatusOK, compartidos)
}

// MarcarReunido godoc
// @Summary      Cerrar caso como reunido
// @Description  Marca un reporte como Reunido (estado=4) guardando opcionalmente historia, foto del reencuentro y si fue gracias a la app/usuario/avistamiento
// @Tags         reportes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path  string                    true  "ID del reporte (UUID)"
// @Param        body  body  dto.MarcarReunidoRequest  false "Datos del reencuentro"
// @Success      200   {object} dto.ReporteMascotaDTO
// @Failure      400   {object} map[string]string
// @Failure      403   {object} map[string]string
// @Failure      404   {object} map[string]string
// @Router       /api/v1/reportes/{id}/reunir [post]
func (h *ReporteMascotaHandler) MarcarReunido(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	rolRaw, _ := c.Get("rol")
	rol, _ := rolRaw.(string)

	var req dto.MarcarReunidoRequest
	_ = c.ShouldBindJSON(&req) // Todos los campos son opcionales

	if req.IDUsuarioAyudante != nil && strings.TrimSpace(*req.IDUsuarioAyudante) != "" {
		if _, err := uuid.Parse(*req.IDUsuarioAyudante); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id_usuario_ayudante inválido"})
			return
		}
	} else {
		req.IDUsuarioAyudante = nil
	}

	if req.IDAvistamientoClave != nil && strings.TrimSpace(*req.IDAvistamientoClave) != "" {
		if _, err := uuid.Parse(*req.IDAvistamientoClave); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id_avistamiento_clave inválido"})
			return
		}
	} else {
		req.IDAvistamientoClave = nil
	}

	updated, err := h.useCase.MarcarReunido(c.Request.Context(), idReporte, idUsuario, rol, repository.ReencuentroDatos{
		HistoriaReencuentro: req.HistoriaReencuentro,
		FotoReencuentro:     req.FotoReencuentro,
		ReunidoConAyudaApp:  req.ReunidoConAyudaApp,
		IDUsuarioAyudante:   req.IDUsuarioAyudante,
		IDAvistamientoClave: req.IDAvistamientoClave,
	})
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrReporteNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrSinPermisoReunir):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo marcar el reporte como reunido"})
		}
		return
	}

	c.JSON(http.StatusOK, dto.ToReporteMascotaDTO(*updated))
}
