package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required" example:"juan@example.com"`
	Password string `json:"password" binding:"required" example:"segura123"`
}

type LoginResponse struct {
	Token   string           `json:"token"`
	Usuario UsuarioSesionDTO `json:"usuario"`
}

// UsuarioSesionDTO contiene únicamente los datos esenciales del usuario autenticado para sesión, navbar, permisos y preferencias geográficas.
type UsuarioSesionDTO struct {
	IDUsuario     string       `json:"id_usuario"`
	Nombre        string       `json:"nombre"`
	Email         string       `json:"email"`
	FotoPerfil    string       `json:"foto_perfil"`
	DNIVerificado bool         `json:"dni_verificado"`
	EstaBaneado   bool         `json:"esta_baneado"`
	IDRol         string       `json:"id_role"`
	Role          *RoleDTO     `json:"role,omitempty"`
	Permisos      []PermisoDTO `json:"permisos"`
	Latitud       *float64     `json:"latitud,omitempty"`
	Longitud      *float64     `json:"longitud,omitempty"`
	Radio         *float64     `json:"radio,omitempty"`
}
