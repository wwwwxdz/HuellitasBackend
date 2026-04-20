package dto

type PermisoDTO struct {
	Vista    string   `json:"vista"`
	Acciones []string `json:"acciones"`
}

type UsuarioPublicoDTO struct {
	IDUsuario   string       `json:"id_usuario,omitempty"`
	Nombre      string       `json:"nombre"`
	Email       string       `json:"email"`
	Telefono    string       `json:"telefono"`
	Departamento string      `json:"departamento"`
	Provincia    string      `json:"provincia"`
	Distrito    string       `json:"distrito"`
	Rol         string       `json:"rol"`
	Permisos    []PermisoDTO `json:"permisos"`
	Activo      bool         `json:"activo"`
	EstaBaneado bool         `json:"esta_baneado"`
	FotoPerfil  string       `json:"foto_perfil"`
	Bio         string       `json:"bio"`
	CreadoEn    string       `json:"creado_en,omitempty"`
}

type CreateUsuarioRequest struct {
	Nombre        string   `json:"nombre" binding:"required"`
	Email         string   `json:"email" binding:"required,email"`
	Password      string   `json:"password" binding:"required,min=6"`
	Telefono      string   `json:"telefono"`
	Departamento  string   `json:"departamento"`
	Provincia     string   `json:"provincia"`
	Distrito      string   `json:"distrito"`
	FotoPerfil    string   `json:"foto_perfil"`
	Bio           string   `json:"bio"`
	Rol           string   `json:"rol"`
	DNIVerificado *bool    `json:"dni_verificado"`
	Activo        *bool    `json:"activo"`
	EstaBaneado   *bool    `json:"esta_baneado"`
}

type UpdateUsuarioRequest struct {
	Nombre        *string `json:"nombre"`
	Email         *string `json:"email"`
	Password      *string `json:"password"`
	Telefono      *string `json:"telefono"`
	Departamento  *string `json:"departamento"`
	Provincia     *string `json:"provincia"`
	Distrito      *string `json:"distrito"`
	FotoPerfil    *string `json:"foto_perfil"`
	Bio           *string `json:"bio"`
	Rol           *string `json:"rol"`
	DNIVerificado *bool  `json:"dni_verificado"`
	Activo        *bool  `json:"activo"`
	EstaBaneado   *bool  `json:"esta_baneado"`
}

type UsuarioStatsDTO struct {
	Total       int64 `json:"total"`
	Activos     int64 `json:"activos"`
	Inactivos   int64 `json:"inactivos"`
	Baneados    int64 `json:"baneados"`
	Desbaneados int64 `json:"desbaneados"`
	Admins      int64 `json:"admins"`
	Moderators  int64 `json:"moderators"`
}

type UpdatePermisosRequest struct {
	Permisos []PermisoDTO `json:"permisos" binding:"required"`
}
