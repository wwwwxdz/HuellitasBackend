package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/http/middleware"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)


type UsuarioHandler struct {
	useCase usecase.UsuarioUseCase
}

func NewUsuarioHandler(uc usecase.UsuarioUseCase) *UsuarioHandler {
	return &UsuarioHandler{uc}
}

// Register godoc
// @Summary      Registrar usuario
// @Description  Registra un nuevo usuario en la plataforma
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        usuario  body      dto.CreateUsuarioRequest  true  "Datos del registro"
// @Success      201      {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios [post]
func (h *UsuarioHandler) Register(c *gin.Context) {
	var req dto.CreateUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Solo un administrador autenticado (validado contra BD) puede especificar un IDRol o IDUsuario personalizado.
	// En registro público siempre se asigna el rol "user" por defecto y un UUID generado por el servidor.
	var idUsuarioReq string
	var idRolReq string
	if callerID, ok := getAuthUserID(c); ok {
		if caller, err := h.useCase.GetByID(c.Request.Context(), callerID); err == nil && caller != nil {
			if caller.HasPermission("usuarios", "editar") || caller.HasPermission("permisos", "editar") {
				if req.IDUsuario != nil {
					idUsuarioReq = *req.IDUsuario
				}
				idRolReq = req.IDRol
			}
		}
	}

	// Mapear DTO a Entidad
	usuario := entity.Usuario{
		IDUsuario:    idUsuarioReq,
		Nombre:       req.Nombre,
		Email:        req.Email,
		Password:     req.Password,
		Telefono:     req.Telefono,
		Departamento: req.Departamento,
		Ciudad:       req.Ciudad,
		Provincia:    req.Provincia,
		Distrito:     req.Distrito,
		FotoPerfil:   req.FotoPerfil,
		Bio:          req.Bio,
		Radio:        req.Radio,
		IDRol:        idRolReq,
	}

	if req.Latitud != nil && req.Longitud != nil {
		usuario.Ubicacion = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}

	if req.DNIVerificado != nil {
		usuario.DNIVerificado = *req.DNIVerificado
	}

	if req.EstaBaneado != nil {
		usuario.EstaBaneado = *req.EstaBaneado
	}


	if err := h.useCase.Register(c.Request.Context(), &usuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolver el perfil reducido
	c.JSON(http.StatusCreated, dto.ToUsuarioPublicoDTO(usuario))
}

// GetByID godoc
// @Summary      Obtener perfil
// @Description  Obtiene el perfil público de un usuario por su ID
// @Tags         usuarios
// @Produce      json
// @Param        id   path      string  true  "ID del usuario"
// @Success      200  {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios/{id} [get]
func (h *UsuarioHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	usuario, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	if c.Query("view") == "profile" {
		c.JSON(http.StatusOK, dto.ToUsuarioPerfilPublicoDTO(*usuario))
		return
	}

	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTO(*usuario))
}

// GetMisAjustes godoc
// @Summary      Obtener ajustes de mi cuenta
// @Description  Devuelve únicamente los datos editables del usuario autenticado (consulta rápida sin conteos)
// @Tags         usuarios
// @Produce      json
// @Success      200  {object}  dto.UsuarioAjustesDTO
// @Router       /api/v1/usuarios/me/ajustes [get]
func (h *UsuarioHandler) GetMisAjustes(c *gin.Context) {
	idVal, exists := c.Get("id_usuario")
	if !exists || idVal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autenticado"})
		return
	}
	usuario, err := h.useCase.GetBasicByID(c.Request.Context(), idVal.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.ToUsuarioAjustesDTO(*usuario))
}

// UpdateMisAjustes godoc
// @Summary      Actualizar ajustes de mi cuenta
// @Description  Actualiza únicamente los campos de perfil y ubicación del usuario autenticado
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        datos body      dto.UpdateAjustesRequest  true  "Datos de perfil y cobertura"
// @Success      200   {object}  dto.UsuarioAjustesDTO
// @Router       /api/v1/usuarios/me/ajustes [put]
func (h *UsuarioHandler) UpdateMisAjustes(c *gin.Context) {
	idVal, exists := c.Get("id_usuario")
	if !exists || idVal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autenticado"})
		return
	}
	var req dto.UpdateAjustesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usuario, err := h.useCase.GetBasicByID(c.Request.Context(), idVal.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	usuario.Password = ""
	if req.Nombre != nil {
		usuario.Nombre = *req.Nombre
	}
	if req.Email != nil {
		usuario.Email = *req.Email
	}
	if req.Telefono != nil {
		usuario.Telefono = *req.Telefono
	}
	if req.Bio != nil {
		usuario.Bio = *req.Bio
	}
	if req.FotoPerfil != nil {
		usuario.FotoPerfil = *req.FotoPerfil
	}
	if req.FotoPortada != nil {
		usuario.FotoPortada = *req.FotoPortada
	}
	if req.Departamento != nil {
		usuario.Departamento = *req.Departamento
	}
	if req.Provincia != nil {
		usuario.Provincia = *req.Provincia
	}
	if req.Distrito != nil {
		usuario.Distrito = *req.Distrito
	}
	if req.Ciudad != nil {
		usuario.Ciudad = *req.Ciudad
	}
	if req.Latitud != nil && req.Longitud != nil {
		usuario.Ubicacion = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}
	if req.Radio != nil {
		usuario.Radio = req.Radio
	}
	if req.PreferenciasNotificacion != nil {
		prefs := *req.PreferenciasNotificacion
		prefs.Normalize()
		usuario.PreferenciasNotificacion = prefs
	}
	usuario.ActualizadoEn = time.Now()

	if err := h.useCase.Update(c.Request.Context(), usuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToUsuarioAjustesDTO(*usuario))
}

// GetMisPreferenciasNotificacion godoc
// @Summary      Obtener preferencias de notificación
// @Description  Devuelve los switches y filtros de cobertura de notificaciones del usuario autenticado
// @Tags         usuarios
// @Produce      json
// @Success      200  {object}  entity.PreferenciasNotificacion
// @Router       /api/v1/usuarios/me/notificaciones-preferencias [get]
func (h *UsuarioHandler) GetMisPreferenciasNotificacion(c *gin.Context) {
	idVal, exists := c.Get("id_usuario")
	if !exists || idVal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autenticado"})
		return
	}
	prefs, err := h.useCase.GetPreferenciasNotificacion(c.Request.Context(), idVal.(string))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, prefs)
}

// UpdateMisPreferenciasNotificacion godoc
// @Summary      Actualizar preferencias de notificación
// @Description  Actualiza total o parcialmente los switches y filtros geográficos de notificaciones del usuario autenticado
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        datos body      dto.UpdatePreferenciasNotificacionRequest  true  "Preferencias a actualizar"
// @Success      200   {object}  entity.PreferenciasNotificacion
// @Router       /api/v1/usuarios/me/notificaciones-preferencias [put]
func (h *UsuarioHandler) UpdateMisPreferenciasNotificacion(c *gin.Context) {
	idVal, exists := c.Get("id_usuario")
	if !exists || idVal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autenticado"})
		return
	}
	var req dto.UpdatePreferenciasNotificacionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	prefs, err := h.useCase.UpdatePreferenciasNotificacion(c.Request.Context(), idVal.(string), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudieron actualizar las preferencias"})
		return
	}
	c.JSON(http.StatusOK, prefs)
}


// GetAll godoc
// @Summary      Listar todos los usuarios
// @Description  Obtiene una lista paginada de todos los usuarios con filtros avanzados
// @Tags         usuarios
// @Produce      json
// @Param        page    query     int     false  "Número de página (default 1)"
// @Param        limit   query     int     false  "Cantidad por página (default 10)"
// @Param        search  query     string  false  "Filtrar por nombre o email"
// @Param        rol     query     string  false  "Filtrar por rol (id_role, staff, none)"
// @Param        estado  query     string  false  "Filtrar por estado (ONLINE, OFFLINE, BANEADO, LIMPIO)"
// @Param        periodo    query     string  false  "Filtrar por tiempo (7d, 30d, 90d, all)"
// @Param        start_date query     string  false  "Fecha inicio (YYYY-MM-DD)"
// @Param        end_date   query     string  false  "Fecha fin (YYYY-MM-DD)"
// @Success      200        {object}  dto.UsuarioListResponse
// @Router       /api/v1/usuarios [get]
func (h *UsuarioHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	filters := repository.UsuarioFilters{
		Search:    c.Query("search"),
		Rol:       c.Query("rol"),
		Estado:    c.Query("estado"),
		Periodo:   c.Query("periodo"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	usuarios, total, err := h.useCase.GetAll(c.Request.Context(), limit, offset, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.UsuarioTablaListResponse{
		Data:    dto.ToUsuarioTablaDTOList(usuarios),
		Total:   total,
		Page:    page,
		Limit:   limit,
		HasMore: int64(page*limit) < total,
	})
}

// GetStats godoc
// @Summary      Obtener estadísticas de usuarios
// @Description  Obtiene el conteo total, activos, inactivos y baneados
// @Tags         usuarios
// @Produce      json
// @Success      200  {object}  dto.UsuarioStatsDTO
// @Router       /api/v1/usuarios/stats [get]
func (h *UsuarioHandler) GetStats(c *gin.Context) {
	stats, err := h.useCase.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.UsuarioStatsDTO{
		Total:       stats.Total,
		Baneados:    stats.Baneados,
		Desbaneados: stats.Desbaneados,
		Admins:      stats.Admins,
		Moderators:  stats.Moderators,
		Activos:     stats.Activos,
	})
}


// UpdatePermisos godoc
// @Summary      Actualizar permisos de un usuario
// @Description  Asigna o reemplaza los permisos (vistas + acciones) de un usuario
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        id       path      string                      true  "ID del usuario"
// @Param        permisos body      dto.UpdatePermisosRequest   true  "Lista de permisos"
// @Success      200      {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios/{id}/permisos [put]
func (h *UsuarioHandler) UpdatePermisos(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdatePermisosRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a entity.PermisoList
	permisos := make(entity.PermisoList, len(req.Permisos))
	for i, p := range req.Permisos {
		permisos[i] = entity.Permiso{
			Vista:    p.Vista,
			Acciones: p.Acciones,
		}
	}

	if err := h.useCase.UpdatePermisos(c.Request.Context(), id, permisos); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTO(*updated))
}
// @Summary      Actualizar perfil y rol
// @Description  Actualiza los datos del perfil de un usuario, incluyendo su rol (id_role)
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "ID del usuario"
// @Param        datos body      dto.UpdateUsuarioRequest  true  "Nuevos datos"
// @Success      200   {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios/{id} [put]
func (h *UsuarioHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Obtener usuario actual para comparación o actualización parcial
	usuario, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	// Actualizar solo los campos que vienen en el request
	if req.Nombre != nil {
		usuario.Nombre = *req.Nombre
	}
	if req.Email != nil {
		usuario.Email = *req.Email
	}
	if req.Password != nil && *req.Password != "" {
		usuario.Password = *req.Password
	} else {
		usuario.Password = ""
	}
	if req.Telefono != nil {
		usuario.Telefono = *req.Telefono
	}
	if req.Departamento != nil {
		usuario.Departamento = *req.Departamento
	}
	if req.Ciudad != nil {
		usuario.Ciudad = *req.Ciudad
	}
	if req.Provincia != nil {
		usuario.Provincia = *req.Provincia
	}
	if req.Distrito != nil {
		usuario.Distrito = *req.Distrito
	}
	if req.Bio != nil {
		usuario.Bio = *req.Bio
	}
	if req.FotoPerfil != nil {
		usuario.FotoPerfil = *req.FotoPerfil
	}
	if req.FotoPortada != nil {
		usuario.FotoPortada = *req.FotoPortada
	}
	idUsuarioAutenticado, _ := getAuthUserID(c)
	esEdicionPropia := idUsuarioAutenticado != "" && idUsuarioAutenticado == id

	if req.DNIVerificado != nil && !esEdicionPropia {
		dniAnterior := usuario.DNIVerificado || usuario.IsVerificado
		dniNuevo := *req.DNIVerificado
		if dniAnterior != dniNuevo {
			if dniNuevo {
				_ = h.useCase.RegistrarEventoModeracion(c.Request.Context(), idUsuarioAutenticado, "verificar_dni", "usuario", id, "Identidad verificada manualmente por el Staff")
			} else {
				_ = h.useCase.RegistrarEventoModeracion(c.Request.Context(), idUsuarioAutenticado, "revocar_dni", "usuario", id, "Verificación de DNI retirada por el Staff")
			}
		}
		usuario.DNIVerificado = dniNuevo
		usuario.IsVerificado = dniNuevo
	}
	if req.EstaBaneado != nil && !esEdicionPropia {
		baneoAnterior := usuario.EstaBaneado
		baneoNuevo := *req.EstaBaneado
		if baneoAnterior != baneoNuevo {
			if baneoNuevo {
				_ = h.useCase.RegistrarEventoModeracion(c.Request.Context(), idUsuarioAutenticado, "banear_usuario", "usuario", id, "Usuario suspendido manualmente desde panel")
			} else {
				_ = h.useCase.RegistrarEventoModeracion(c.Request.Context(), idUsuarioAutenticado, "desbanear_usuario", "usuario", id, "Suspensión levantada manualmente desde panel")
			}
		}
		usuario.EstaBaneado = baneoNuevo
		middleware.InvalidateBanCache(id)
	}
	if req.Latitud != nil && req.Longitud != nil {
		usuario.Ubicacion = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}
	if req.Radio != nil {
		usuario.Radio = req.Radio
	}
	if req.PreferenciasNotificacion != nil {
		prefs := *req.PreferenciasNotificacion
		prefs.Normalize()
		usuario.PreferenciasNotificacion = prefs
	}
	rolCambio := false
	rolAnteriorNombre := "Sin Rol"
	if usuario.Role != nil && usuario.Role.Nombre != "" {
		rolAnteriorNombre = usuario.Role.Nombre
	}
	if req.IDRol != nil && !esEdicionPropia {
		if usuario.IDRol != *req.IDRol {
			rolCambio = true
		}
		usuario.IDRol = *req.IDRol
	}
	usuario.ActualizadoEn = time.Now()

	if err := h.useCase.Update(c.Request.Context(), usuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Re-fetch para que el objeto Role refleje el nuevo id_role
	updated, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener usuario actualizado"})
		return
	}

	if rolCambio {
		rolNuevoNombre := "Sin Rol"
		if updated.Role != nil && updated.Role.Nombre != "" {
			rolNuevoNombre = updated.Role.Nombre
		}
		razon := fmt.Sprintf("Rol actualizado de '%s' a '%s' por el Staff", rolAnteriorNombre, rolNuevoNombre)
		_ = h.useCase.RegistrarEventoModeracion(c.Request.Context(), idUsuarioAutenticado, "cambiar_rol", "usuario", id, razon)
	}

	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTO(*updated))
}

// UpdatePassword godoc
// @Summary      Actualizar contraseña
// @Description  Cambia la contraseña de un usuario por su ID
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "ID del usuario"
// @Param        datos body      dto.UpdatePasswordRequest true  "Nueva contraseña"
// @Success      200   {object}  map[string]string
// @Router       /api/v1/usuarios/{id}/password [put]
func (h *UsuarioHandler) UpdatePassword(c *gin.Context) {
	id := c.Param("id")
	rol, _ := c.Get("rol")

	var req dto.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Regla: Si no es admin, se requiere verificación por teléfono
	if rol != "admin" {
		usuario, err := h.useCase.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		if req.Telefono == "" || usuario.Telefono != req.Telefono {
			c.JSON(http.StatusForbidden, gin.H{"error": "Se requiere el número de teléfono vinculado para cambiar la contraseña"})
			return
		}
	}

	if err := h.useCase.UpdatePassword(c.Request.Context(), id, req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "contraseña actualizada correctamente"})
}

// RequestCode godoc
// @Summary      Solicitar código de recuperación (Público)
// @Description  Genera un código de 6 dígitos y lo envía al correo vinculado
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        datos body      dto.RequestCodeRequest true  "Identificador (Email o Teléfono)"
// @Success      200   {object}  map[string]string
// @Router       /auth/request-code [post]
func (h *UsuarioHandler) RequestCode(c *gin.Context) {
	var req dto.RequestCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador requerido"})
		return
	}

	code, err := h.useCase.RequestRecoveryCode(c.Request.Context(), req.Identifier)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	resp := gin.H{"mensaje": "Código enviado correctamente"}
	if gin.Mode() != gin.ReleaseMode && os.Getenv("APP_ENV") != "production" {
		resp["code"] = code
	}
	c.JSON(http.StatusOK, resp)
}

// ResetPasswordWithCode godoc
// @Summary      Restablecer contraseña con código (Público)
// @Description  Valida el código de 6 dígitos y actualiza la contraseña
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        datos body      dto.ResetPasswordWithCodeRequest true  "Datos de restablecimiento"
// @Success      200   {object}  map[string]string
// @Router       /auth/reset-password [post]
func (h *UsuarioHandler) ResetPasswordWithCode(c *gin.Context) {
	var req dto.ResetPasswordWithCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.ResetPasswordWithCode(c.Request.Context(), req.Identifier, req.Code, req.NewPassword); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "Contraseña actualizada con éxito"})
}

// RequestRegisterCode godoc
// @Summary      Solicitar código de registro (Público)
// @Description  Genera un código de 6 dígitos para un nuevo correo
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        datos body      dto.RequestRegisterCodeRequest true  "Correo electrónico"
// @Success      200   {object}  map[string]string
// @Router       /auth/request-register-code [post]
func (h *UsuarioHandler) RequestRegisterCode(c *gin.Context) {
	var req dto.RequestRegisterCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email requerido"})
		return
	}

	code, err := h.useCase.RequestRegistrationCode(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp := gin.H{"mensaje": "Código de registro enviado correctamente"}
	if gin.Mode() != gin.ReleaseMode && os.Getenv("APP_ENV") != "production" {
		resp["code"] = code
	}
	c.JSON(http.StatusOK, resp)
}

// RegisterWithCode godoc
// @Summary      Registrar con código (Público)
// @Description  Completa el registro validando el código
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        datos body      dto.RegisterWithCodeRequest true  "Datos de registro"
// @Success      201   {object}  dto.UsuarioPublicoDTO
// @Router       /auth/register-with-code [post]
func (h *UsuarioHandler) RegisterWithCode(c *gin.Context) {
	var req dto.RegisterWithCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usuario, err := h.useCase.RegisterWithCode(c.Request.Context(), req.Email, req.Code, req.Nombre, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToUsuarioPublicoDTO(*usuario))
}

// Delete godoc
// @Summary      Eliminar usuario
// @Description  Elimina un usuario por su ID
// @Tags         usuarios
// @Produce      json
// @Param        id   path      string  true  "ID del usuario"
// @Success      200  {object}  map[string]string
// @Router       /api/v1/usuarios/{id} [delete]
func (h *UsuarioHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "usuario eliminado"})
}
// SearchMentions godoc
// @Summary      Buscar usuarios para menciones
// @Description  Busca usuarios por nombre para sugerencias de menciones (@). Requiere estar autenticado.
// @Tags         usuarios
// @Produce      json
// @Param        q    query     string  true  "Nombre a buscar"
// @Success      200  {array}   dto.UsuarioMencionDTO
// @Router       /api/v1/usuarios/menciones [get]
func (h *UsuarioHandler) SearchMentions(c *gin.Context) {
	q := c.Query("q")
	usuarios, err := h.useCase.SearchMentions(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	res := make([]dto.UsuarioMencionDTO, len(usuarios))
	for i, u := range usuarios {
		res[i] = dto.UsuarioMencionDTO{
			IDUsuario:  u.IDUsuario,
			Nombre:     u.Nombre,
			FotoPerfil: u.FotoPerfil,
		}
	}

	c.JSON(http.StatusOK, res)
}

func (h *UsuarioHandler) UpdateFCMToken(c *gin.Context) {
	idUsuario, _ := c.Get("id_usuario")
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token es requerido"})
		return
	}

	if err := h.useCase.UpdateFCMToken(c.Request.Context(), idUsuario.(string), req.Token); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensaje": "token fcm actualizado"})
}

// GetActividad godoc
// @Summary      Obtener historial de actividad de un usuario
// @Description  Retorna los eventos cronológicos de auditoría y moderación del usuario
// @Tags         usuarios
// @Produce      json
// @Param        id     path     string  true   "ID del usuario"
// @Param        page   query    int     false  "Número de página (default 1)"
// @Param        limit  query    int     false  "Límite de resultados (default 10)"
// @Param        tipo   query    string  false  "Filtro por tipo: todos, seguridad, moderacion, actividad"
// @Success      200    {object} dto.UsuarioActividadResponse
// @Router       /api/v1/usuarios/{id}/actividad [get]
func (h *UsuarioHandler) GetActividad(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de usuario es requerido"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	tipo := c.Query("tipo")

	res, err := h.useCase.GetActividad(c.Request.Context(), id, page, limit, tipo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
}

