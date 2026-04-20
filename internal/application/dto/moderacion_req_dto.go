package dto

type BanearUsuarioRequest struct {
	Razon string `json:"razon" binding:"required" example:"Incumplimiento de las normas de la comunidad."`
}

type BloquearUsuarioRequest struct {
	Razon string `json:"razon" example:"El usuario es spammer."`
}

