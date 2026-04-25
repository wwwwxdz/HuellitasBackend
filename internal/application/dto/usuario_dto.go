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
	Departamento string       `json:"departamento"`
	Ciudad       string       `json:"ciudad"`
	Provincia    string      `json:"provincia"`
	Distrito    string       `json:"distrito"`
	Rol         string       `json:"rol"`
	Permisos    []PermisoDTO `json:"permisos"`
	EstaBaneado bool         `json:"esta_baneado"`
	FotoPerfil  string       `json:"foto_perfil"`
	Bio         string       `json:"bio"`
	Activo      bool         `json:"activo"`
	IDRol       string       `json:"id_rol"`
	Role        *RoleDTO     `json:"role,omitempty"`
	CreadoEn    string       `json:"creado_en,omitempty"`
}

type CreateUsuarioRequest struct {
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
	Rol           string   `json:"rol"`
	DNIVerificado *bool    `json:"dni_verificado"`
	EstaBaneado   *bool    `json:"esta_baneado"`
	IDRol         string   `json:"id_rol"`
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
	Bio           *string `json:"bio"`
	Rol           *string `json:"rol"`
	DNIVerificado *bool  `json:"dni_verificado"`
	EstaBaneado   *bool  `json:"esta_baneado"`
	IDRol         *string `json:"id_rol"`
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
