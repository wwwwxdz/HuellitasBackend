package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required" example:"juan@example.com"`
	Password string `json:"password" binding:"required" example:"segura123"`
}

type LoginResponse struct {
	Token   string            `json:"token"`
	Usuario UsuarioPublicoDTO `json:"usuario"`
}
