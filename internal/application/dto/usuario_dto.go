package dto

import "mascotas/internal/domain/entity"

type PermisoDTO struct {
	Vista    string   `json:"vista"`
	Acciones []string `json:"acciones"`
}


type UsuarioPublicoDTO struct {
	IDUsuario     string       `json:"id_usuario,omitempty"`
	Nombre        string       `json:"nombre"`
	Email         string       `json:"email"`
	Telefono      string       `json:"telefono"`
	Departamento  string       `json:"departamento"`
	Ciudad        string       `json:"ciudad"`
	Provincia     string       `json:"provincia"`
	Distrito      string       `json:"distrito"`
	Permisos      []PermisoDTO `json:"permisos"`
	DNIVerificado bool         `json:"dni_verificado"`
	EstaBaneado   bool         `json:"esta_baneado"`
	BaneadoHasta  *string      `json:"baneado_hasta,omitempty"`
	Restricciones []any        `json:"restricciones,omitempty"`
	FotoPerfil    string       `json:"foto_perfil"`
	FotoPortada   string       `json:"foto_portada"`
	Bio           string       `json:"bio"`
	Activo        bool         `json:"activo"`
	Latitud                  *float64                        `json:"latitud,omitempty"`
	Longitud                 *float64                        `json:"longitud,omitempty"`
	Radio                    *float64                        `json:"radio,omitempty"`
	PreferenciasNotificacion entity.PreferenciasNotificacion `json:"preferencias_notificacion"`
	IDRol                    string                          `json:"id_role"`
	Role               *RoleDTO     `json:"role,omitempty"`
	CreadoEn           string       `json:"creado_en,omitempty"`
	ReportesCreados    *int64       `json:"reportes_creados,omitempty"`
	DenunciasHechas    *int64       `json:"denuncias_hechas,omitempty"`
	DenunciasRecibidas *int64       `json:"denuncias_recibidas,omitempty"`
}

type CreateUsuarioRequest struct {
	IDUsuario     *string  `json:"id_usuario,omitempty"`
	Nombre        string   `json:"nombre" binding:"required"`
	Email         string   `json:"email" binding:"required,email"`
	Password      string   `json:"password" binding:"required,min=6"`
	Telefono      string   `json:"telefono"`
	Departamento  string   `json:"departamento"`
	Ciudad        string   `json:"ciudad"`
	Provincia     string   `json:"provincia"`
	Distrito      string   `json:"distrito"`
	FotoPerfil    string   `json:"foto_perfil"`
	Bio           string   `json:"bio"`
	DNIVerificado *bool    `json:"dni_verificado"`
	EstaBaneado   *bool    `json:"esta_baneado"`
	Latitud       *float64 `json:"latitud"`
	Longitud      *float64 `json:"longitud"`
	Radio         *float64 `json:"radio"`
	IDRol         string   `json:"id_role"`
}

type UpdateUsuarioRequest struct {
	Nombre        *string `json:"nombre"`
	Email         *string `json:"email"`
	Password      *string `json:"password"`
	Telefono      *string `json:"telefono"`
	Departamento  *string `json:"departamento"`
	Ciudad        *string `json:"ciudad"`
	Provincia     *string `json:"provincia"`
	Distrito      *string `json:"distrito"`
	FotoPerfil    *string `json:"foto_perfil"`
	FotoPortada   *string `json:"foto_portada"`
	Bio           *string `json:"bio"`
	DNIVerificado *bool  `json:"dni_verificado"`
	EstaBaneado   *bool  `json:"esta_baneado"`
	Latitud                  *float64                         `json:"latitud"`
	Longitud                 *float64                         `json:"longitud"`
	Radio                    *float64                         `json:"radio"`
	PreferenciasNotificacion *entity.PreferenciasNotificacion `json:"preferencias_notificacion"`
	IDRol                    *string                          `json:"id_role"` // ID del nuevo rol a asignar
}

// UsuarioAjustesDTO contiene únicamente los datos necesarios en la vista de Ajustes de cuenta.
type UsuarioAjustesDTO struct {
	IDUsuario                string                          `json:"id_usuario"`
	Nombre                   string                          `json:"nombre"`
	Email                    string                          `json:"email"`
	Telefono                 string                          `json:"telefono"`
	Bio                      string                          `json:"bio"`
	FotoPerfil               string                          `json:"foto_perfil"`
	FotoPortada              string                          `json:"foto_portada"`
	Departamento             string                          `json:"departamento"`
	Provincia                string                          `json:"provincia"`
	Distrito                 string                          `json:"distrito"`
	Ciudad                   string                          `json:"ciudad"`
	Latitud                  *float64                        `json:"latitud,omitempty"`
	Longitud                 *float64                        `json:"longitud,omitempty"`
	Radio                    *float64                        `json:"radio,omitempty"`
	PreferenciasNotificacion entity.PreferenciasNotificacion `json:"preferencias_notificacion"`
	DNIVerificado            bool                            `json:"dni_verificado"`
}

// UpdateAjustesRequest permite al usuario autenticado editar únicamente sus datos de perfil y ubicación.
type UpdateAjustesRequest struct {
	Nombre                   *string                          `json:"nombre"`
	Email                    *string                          `json:"email"`
	Telefono                 *string                          `json:"telefono"`
	Bio                      *string                          `json:"bio"`
	FotoPerfil               *string                          `json:"foto_perfil"`
	FotoPortada              *string                          `json:"foto_portada"`
	Departamento             *string                          `json:"departamento"`
	Provincia                *string                          `json:"provincia"`
	Distrito                 *string                          `json:"distrito"`
	Ciudad                   *string                          `json:"ciudad"`
	Latitud                  *float64                         `json:"latitud"`
	Longitud                 *float64                         `json:"longitud"`
	Radio                    *float64                         `json:"radio"`
	PreferenciasNotificacion *entity.PreferenciasNotificacion `json:"preferencias_notificacion"`
}

// UpdatePreferenciasNotificacionRequest permite actualizar parcialmente o totalmente las preferencias de notificación.
type UpdatePreferenciasNotificacionRequest struct {
	AlertasCercanas *bool     `json:"alertas_cercanas"`
	Avistamientos   *bool     `json:"avistamientos"`
	Mensajes        *bool     `json:"mensajes"`
	Menciones       *bool     `json:"menciones"`
	Comentarios     *bool     `json:"comentarios"`
	Likes           *bool     `json:"likes"`
	EstadosReporte  *[]int    `json:"estados_reporte"`
	EspeciesIDs     *[]string `json:"especies_ids"`
}

type UsuarioStatsDTO struct {
	Total       int64 `json:"total"`
	Baneados    int64 `json:"baneados"`
	Desbaneados int64 `json:"desbaneados"`
	Admins      int64 `json:"admins"`
	Moderators  int64 `json:"moderators"`
	Activos     int64 `json:"activos"`
}

type UpdatePermisosRequest struct {
	Permisos []PermisoDTO `json:"permisos" binding:"required"`
}

type UpdatePasswordRequest struct {
	Password string `json:"password" binding:"required,min=6"`
	Telefono string `json:"telefono"` // Opcional para admin, obligatorio para otros
}

type RequestCodeRequest struct {
	Identifier string `json:"identifier" binding:"required"` // Email o Teléfono
}

type ResetPasswordWithCodeRequest struct {
	Identifier  string `json:"identifier" binding:"required"`
	Code        string `json:"code" binding:"required,len=6"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type RequestRegisterCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type RegisterWithCodeRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Code     string `json:"code" binding:"required,len=6"`
	Nombre   string `json:"nombre" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// UsuarioListResponse es la respuesta paginada de usuarios.
type UsuarioListResponse struct {
	Data    []UsuarioPublicoDTO `json:"data"`
	Total   int64               `json:"total"`
	Page    int                 `json:"page"`
	Limit   int                 `json:"limit"`
	HasMore bool                `json:"has_more"`
}

// UsuarioTablaDTO es un DTO ligero optimizado para listados/tablas de usuarios.
type UsuarioTablaDTO struct {
	IDUsuario     string   `json:"id_usuario"`
	Nombre        string   `json:"nombre"`
	Email         string   `json:"email"`
	FotoPerfil    string   `json:"foto_perfil,omitempty"`
	IDRol         string   `json:"id_role,omitempty"`
	Role          *RoleDTO `json:"role,omitempty"`
	Activo        bool     `json:"activo"`
	EstaBaneado   bool     `json:"esta_baneado"`
	BaneadoHasta  *string  `json:"baneado_hasta,omitempty"`
	DNIVerificado bool     `json:"dni_verificado"`
	CreadoEn      string   `json:"creado_en"`
}

type UsuarioTablaListResponse struct {
	Data    []UsuarioTablaDTO `json:"data"`
	Total   int64             `json:"total"`
	Page    int               `json:"page"`
	Limit   int               `json:"limit"`
	HasMore bool              `json:"has_more"`
}
// UsuarioMencionDTO es una estructura ligera para sugerencias de menciones (@).
type UsuarioMencionDTO struct {
	IDUsuario  string `json:"id_usuario"`
	Nombre     string `json:"nombre"`
	FotoPerfil string `json:"foto_perfil"`
}
func ToUsuarioMencionDTO(u entity.Usuario) UsuarioMencionDTO {
	return UsuarioMencionDTO{
		IDUsuario:  u.IDUsuario,
		Nombre:     u.Nombre,
		FotoPerfil: u.FotoPerfil,
	}
}

// RoleResumenDTO expone solo los datos visuales del rol (sin permisos internos).
type RoleResumenDTO struct {
	Nombre string `json:"nombre"`
	Slug   string `json:"slug"`
	Color  string `json:"color,omitempty"`
}

// UsuarioPerfilPublicoDTO expone únicamente los datos públicos necesarios en /perfil (?view=profile),
// evitando filtrar email, teléfono, GPS, preferencias, permisos o conteos de denuncias.
type UsuarioPerfilPublicoDTO struct {
	IDUsuario    string          `json:"id_usuario"`
	Nombre       string          `json:"nombre"`
	FotoPerfil   string          `json:"foto_perfil,omitempty"`
	FotoPortada  string          `json:"foto_portada,omitempty"`
	Bio          string          `json:"bio,omitempty"`
	Departamento string          `json:"departamento,omitempty"`
	Provincia    string          `json:"provincia,omitempty"`
	Distrito     string          `json:"distrito,omitempty"`
	IsVerificado bool            `json:"is_verificado"`
	CreadoEn     string          `json:"creado_en,omitempty"`
	Role         *RoleResumenDTO `json:"role,omitempty"`
}

func ToUsuarioPerfilPublicoDTO(u entity.Usuario) UsuarioPerfilPublicoDTO {
	var roleResumen *RoleResumenDTO
	if u.Role != nil {
		roleResumen = &RoleResumenDTO{
			Nombre: u.Role.Nombre,
			Slug:   u.Role.Slug,
			Color:  u.Role.Color,
		}
	}
	creadoEn := ""
	if !u.CreadoEn.IsZero() {
		creadoEn = u.CreadoEn.Format("2006-01-02T15:04:05Z07:00")
	}
	return UsuarioPerfilPublicoDTO{
		IDUsuario:    u.IDUsuario,
		Nombre:       u.Nombre,
		FotoPerfil:   u.FotoPerfil,
		FotoPortada:  u.FotoPortada,
		Bio:          u.Bio,
		Departamento: u.Departamento,
		Provincia:    u.Provincia,
		Distrito:     u.Distrito,
		IsVerificado: u.DNIVerificado || u.IsVerificado,
		CreadoEn:     creadoEn,
		Role:         roleResumen,
	}
}

// UsuarioActividadDTO representa un evento de auditoría en la línea de tiempo del usuario.
type UsuarioActividadDTO struct {
	ID          string         `json:"id"`
	Tipo        string         `json:"tipo"`       // seguridad | moderacion | actividad
	Severidad   string         `json:"severidad"`  // warn | danger | info | success
	Titulo      string         `json:"titulo"`
	Descripcion string         `json:"descripcion"`
	Fecha       string         `json:"fecha"`
	IP          string         `json:"ip,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// UsuarioActividadResponse representa la respuesta paginada del historial de actividad.
type UsuarioActividadResponse struct {
	Data    []UsuarioActividadDTO `json:"data"`
	Total   int64                 `json:"total"`
	Page    int                   `json:"page"`
	Limit   int                   `json:"limit"`
	HasMore bool                  `json:"has_more"`
}

