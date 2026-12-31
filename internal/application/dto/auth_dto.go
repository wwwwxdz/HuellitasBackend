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

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token,omitempty"`
}

type LoginResponse struct {
	Token        string            `json:"token"`
	RefreshToken string            `json:"refresh_token,omitempty"`
	Usuario      UsuarioPublicoDTO `json:"usuario"`
}
