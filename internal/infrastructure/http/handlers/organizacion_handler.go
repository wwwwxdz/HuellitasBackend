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

type OrganizacionHandler struct {
	useCase usecase.OrganizacionUseCase
}

func NewOrganizacionHandler(uc usecase.OrganizacionUseCase) *OrganizacionHandler {
	return &OrganizacionHandler{useCase: uc}
}

func (h *OrganizacionHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrOrgDatosInvalidos),
		errors.Is(err, usecase.ErrOrgAccionInvalida),
		errors.Is(err, usecase.ErrOrgRolInvalido),
		errors.Is(err, usecase.ErrOrgNoPuedeRemoverOwner),
		errors.Is(err, usecase.ErrOrgNoAprobada):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrOrgSolicitudPendiente),
		errors.Is(err, usecase.ErrOrgLimiteAlcanzado),
		errors.Is(err, usecase.ErrOrgYaEsMiembro),
		errors.Is(err, usecase.ErrOrgInvitacionPendiente),
		errors.Is(err, usecase.ErrOrgInvitacionYaResuelta):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrOrgNoAutorizada):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrOrgNoEncontrada),
		errors.Is(err, usecase.ErrOrgUsuarioNoEncontrado),
		errors.Is(err, usecase.ErrOrgInvitacionNoEncontrada):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// CrearSolicitud godoc
// @Summary      Solicitar creación de organización aliada
// @Description  Crea una veterinaria, albergue o colectivo en estado pendiente y registra al usuario como propietario (owner)
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      dto.CreateOrganizacionSolicitudRequest  true  "Datos de la solicitud"
// @Success      201   {object}  dto.OrganizacionDTO
// @Router       /api/v1/organizaciones/solicitud [post]
func (h *OrganizacionHandler) CrearSolicitud(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateOrganizacionSolicitudRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.CrearSolicitud(c.Request.Context(), idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListarMisOrganizaciones godoc
// @Summary      Listar mis organizaciones
// @Description  Lista las organizaciones (pendientes, aprobadas o rechazadas) donde el usuario autenticado es miembro
// @Tags         organizaciones
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}  dto.OrganizacionDTO
// @Router       /api/v1/organizaciones/mis-organizaciones [get]
func (h *OrganizacionHandler) ListarMisOrganizaciones(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	res, err := h.useCase.ListarMisOrganizaciones(c.Request.Context(), idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarPublicas godoc
// @Summary      Directorio público de aliados
// @Description  Devuelve organizaciones aprobadas filtrables por tipo, ubicación textual o radio geográfico
// @Tags         organizaciones
// @Produce      json
// @Param        tipo       query  string   false  "veterinaria | albergue | rescatista"
// @Param        ubicacion  query  string   false  "Ciudad, distrito o nombre"
// @Param        lat        query  number   false  "Latitud"
// @Param        lng        query  number   false  "Longitud"
// @Param        radio      query  number   false  "Radio en kilómetros"
// @Param        page       query  int      false  "Página"
// @Param        limit      query  int      false  "Límite"
// @Success      200  {object}  dto.OrganizacionesPaginatedDTO
// @Router       /api/v1/organizaciones [get]
func (h *OrganizacionHandler) ListarPublicas(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	filter := repository.OrganizacionPublicFilter{
		Tipo:      c.Query("tipo"),
		Ubicacion: c.Query("ubicacion"),
		Page:      page,
		Limit:     limit,
	}

	if latStr, lngStr := c.Query("lat"), c.Query("lng"); latStr != "" && lngStr != "" {
		if lat, err1 := strconv.ParseFloat(latStr, 64); err1 == nil {
			if lng, err2 := strconv.ParseFloat(lngStr, 64); err2 == nil {
				filter.Lat = &lat
				filter.Lng = &lng
				radio := 15.0
				if rStr := c.Query("radio"); rStr != "" {
					if rVal, err3 := strconv.ParseFloat(rStr, 64); err3 == nil && rVal > 0 {
						radio = rVal
					}
				}
				filter.RadioKm = &radio
			}
		}
	}

	res, err := h.useCase.ListarPublicas(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ObtenerPorSlug godoc
// @Summary      Perfil público de una organización
// @Description  Obtiene los detalles públicos de una organización aprobada por su slug (o pendiente si el solicitante es miembro)
// @Tags         organizaciones
// @Produce      json
// @Param        slug  path  string  true  "Slug de la organización"
// @Success      200   {object}  dto.OrganizacionDTO
// @Router       /api/v1/organizaciones/{slug} [get]
func (h *OrganizacionHandler) ObtenerPorSlug(c *gin.Context) {
	slug := c.Param("id")
	idSolicitante := c.GetString("id_usuario")

	res, err := h.useCase.ObtenerPorSlug(c.Request.Context(), slug, idSolicitante)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// Actualizar godoc
// @Summary      Actualizar perfil de organización
// @Description  Actualiza los datos de una organización (solo owner o admin)
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                         true  "ID de la organización"
// @Param        body  body  dto.UpdateOrganizacionRequest  true  "Campos a actualizar"
// @Success      200   {object}  dto.OrganizacionDTO
// @Router       /api/v1/organizaciones/{id} [patch]
func (h *OrganizacionHandler) Actualizar(c *gin.Context) {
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

	var req dto.UpdateOrganizacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.Actualizar(c.Request.Context(), idOrg, idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarMiembros godoc
// @Summary      Listar miembros de una organización
// @Tags         organizaciones
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "ID de la organización"
// @Success      200  {array}  dto.OrganizacionMiembroDTO
// @Router       /api/v1/organizaciones/{id}/miembros [get]
func (h *OrganizacionHandler) ListarMiembros(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	res, err := h.useCase.ListarMiembros(c.Request.Context(), idOrg, idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// AgregarMiembro godoc
// @Summary      Agregar o actualizar miembro de organización
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                    true  "ID de la organización"
// @Param        body  body  dto.UpsertMiembroRequest  true  "Usuario y rol"
// @Success      200   {object}  dto.OrganizacionMiembroDTO
// @Router       /api/v1/organizaciones/{id}/miembros [post]
func (h *OrganizacionHandler) AgregarMiembro(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	var req dto.UpsertMiembroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.AgregarMiembro(c.Request.Context(), idOrg, idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// EliminarMiembro godoc
// @Summary      Eliminar miembro de organización
// @Tags         organizaciones
// @Security     ApiKeyAuth
// @Param        id       path  string  true  "ID de la organización"
// @Param        user_id  path  string  true  "ID del usuario miembro"
// @Success      204
// @Router       /api/v1/organizaciones/{id}/miembros/{user_id} [delete]
func (h *OrganizacionHandler) EliminarMiembro(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	idTarget := c.Param("user_id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}
	if _, err := uuid.Parse(idTarget); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de usuario inválido"})
		return
	}

	if err := h.useCase.EliminarMiembro(c.Request.Context(), idOrg, idUsuario, idTarget); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ActualizarRolMiembro godoc
// @Summary      Cambiar el rol de un miembro de la organización
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id       path  string                           true  "ID de la organización"
// @Param        user_id  path  string                           true  "ID del usuario miembro"
// @Param        body     body  dto.ActualizarRolMiembroRequest  true  "Nuevo rol (admin | editor)"
// @Success      200      {object}  dto.OrganizacionMiembroDTO
// @Router       /api/v1/organizaciones/{id}/miembros/{user_id} [patch]
func (h *OrganizacionHandler) ActualizarRolMiembro(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	idTarget := c.Param("user_id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}
	if _, err := uuid.Parse(idTarget); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de usuario inválido"})
		return
	}

	var req dto.ActualizarRolMiembroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.ActualizarRolMiembro(c.Request.Context(), idOrg, idUsuario, idTarget, req.Rol)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// TransferirPropiedad godoc
// @Summary      Transferir la propiedad (owner) de la organización a otro miembro
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                          true  "ID de la organización"
// @Param        body  body  dto.TransferirPropiedadRequest  true  "ID del nuevo propietario"
// @Success      204
// @Router       /api/v1/organizaciones/{id}/transferir-propiedad [post]
func (h *OrganizacionHandler) TransferirPropiedad(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	var req dto.TransferirPropiedadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := uuid.Parse(req.NuevoOwnerID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nuevo_owner_id inválido"})
		return
	}

	if err := h.useCase.TransferirPropiedad(c.Request.Context(), idOrg, idUsuario, req.NuevoOwnerID); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// InvitarMiembro godoc
// @Summary      Invitar a un usuario al equipo de una organización
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                     true  "ID de la organización"
// @Param        body  body  dto.InvitarMiembroRequest  true  "Usuario (id_usuario o email) y rol"
// @Success      201   {object}  dto.OrganizacionInvitacionDTO
// @Router       /api/v1/organizaciones/{id}/miembros/invitar [post]
func (h *OrganizacionHandler) InvitarMiembro(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	var req dto.InvitarMiembroRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.InvitarMiembro(c.Request.Context(), idOrg, idUsuario, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListarInvitacionesOrganizacion godoc
// @Summary      Listar invitaciones pendientes de una organización
// @Tags         organizaciones
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id  path  string  true  "ID de la organización"
// @Success      200  {array}  dto.OrganizacionInvitacionDTO
// @Router       /api/v1/organizaciones/{id}/invitaciones [get]
func (h *OrganizacionHandler) ListarInvitacionesOrganizacion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	res, err := h.useCase.ListarInvitacionesOrganizacion(c.Request.Context(), idOrg, idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// CancelarInvitacion godoc
// @Summary      Cancelar una invitación pendiente de la organización
// @Tags         organizaciones
// @Security     ApiKeyAuth
// @Param        id      path  string  true  "ID de la organización"
// @Param        inv_id  path  string  true  "ID de la invitación"
// @Success      204
// @Router       /api/v1/organizaciones/{id}/invitaciones/{inv_id} [delete]
func (h *OrganizacionHandler) CancelarInvitacion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idOrg := c.Param("id")
	idInv := c.Param("inv_id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}
	if _, err := uuid.Parse(idInv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de invitación inválido"})
		return
	}

	if err := h.useCase.CancelarInvitacion(c.Request.Context(), idOrg, idUsuario, idInv); err != nil {
		h.handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ListarMisInvitaciones godoc
// @Summary      Listar invitaciones pendientes del usuario autenticado
// @Tags         organizaciones
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}  dto.OrganizacionInvitacionDTO
// @Router       /api/v1/organizaciones/invitaciones [get]
func (h *OrganizacionHandler) ListarMisInvitaciones(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	res, err := h.useCase.ListarMisInvitaciones(c.Request.Context(), idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ObtenerInvitacion godoc
// @Summary      Obtener detalle de una invitación por ID
// @Tags         organizaciones
// @Produce      json
// @Security     ApiKeyAuth
// @Param        inv_id  path  string  true  "ID de la invitación"
// @Success      200  {object}  dto.OrganizacionInvitacionDTO
// @Router       /api/v1/organizaciones/invitaciones/{inv_id} [get]
func (h *OrganizacionHandler) ObtenerInvitacion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idInv := c.Param("inv_id")
	if _, err := uuid.Parse(idInv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de invitación inválido"})
		return
	}

	res, err := h.useCase.ObtenerInvitacion(c.Request.Context(), idInv, idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ResponderInvitacion godoc
// @Summary      Aceptar o rechazar una invitación a una organización
// @Tags         organizaciones
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        inv_id  path  string                          true  "ID de la invitación"
// @Param        body    body  dto.ResponderInvitacionRequest  true  "Aceptar (true) o rechazar (false)"
// @Success      200     {object}  dto.OrganizacionInvitacionDTO
// @Router       /api/v1/organizaciones/invitaciones/{inv_id}/responder [post]
func (h *OrganizacionHandler) ResponderInvitacion(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	idInv := c.Param("inv_id")
	if _, err := uuid.Parse(idInv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de invitación inválido"})
		return
	}

	var req dto.ResponderInvitacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.ResponderInvitacion(c.Request.Context(), idInv, idUsuario, req.Aceptar)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// ListarAdmin godoc
// @Summary      Bandeja administrativa de organizaciones
// @Tags         admin
// @Produce      json
// @Security     ApiKeyAuth
// @Param        estado  query  string  false  "pendiente | aprobado | rechazado | suspendido"
// @Param        page    query  int     false  "Página"
// @Param        limit   query  int     false  "Límite"
// @Success      200  {object}  dto.OrganizacionesPaginatedDTO
// @Router       /api/v1/admin/organizaciones [get]
func (h *OrganizacionHandler) ListarAdmin(c *gin.Context) {
	estado := c.Query("estado")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	res, err := h.useCase.ListarAdmin(c.Request.Context(), estado, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// RevisarSolicitud godoc
// @Summary      Aprobar, rechazar o suspender organización
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path  string                          true  "ID de la organización"
// @Param        body  body  dto.RevisarOrganizacionRequest  true  "Acción y motivo opcional"
// @Success      200   {object}  dto.OrganizacionDTO
// @Router       /api/v1/admin/organizaciones/{id}/revisar [patch]
func (h *OrganizacionHandler) RevisarSolicitud(c *gin.Context) {
	idModerador := c.GetString("id_usuario")
	idOrg := c.Param("id")
	if _, err := uuid.Parse(idOrg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de organización inválido"})
		return
	}

	var req dto.RevisarOrganizacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.useCase.RevisarSolicitud(c.Request.Context(), idOrg, idModerador, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}
