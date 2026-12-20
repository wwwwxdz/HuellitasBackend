package dto

type LoginRequest struct {
	Email    string `json:"email" binding:"required" example:"juan@example.com"`
	Password string `json:"password" binding:"required" example:"segura123"`
}

type GoogleLoginRequest struct {
	AccessToken string `json:"access_token" binding:"required" example:"ya29.a0AfH6SMC..."`
}

type FacebookLoginRequest struct {
	AccessToken string `json:"access_token" binding:"required" example:"EAABsbCS1iHgBA..."`
}

type LoginResponse struct {
	Token   string            `json:"token"`
	Usuario UsuarioPublicoDTO `json:"usuario"`
}
