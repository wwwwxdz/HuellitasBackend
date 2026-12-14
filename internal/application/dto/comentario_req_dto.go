package dto

type CreateComentarioRequest struct {
	Contenido string `json:"contenido" binding:"required" example:"He visto a esta mascota cerca de la plaza."`
}
