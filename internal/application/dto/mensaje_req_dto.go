package dto

// CreateMensajeRequest define el cuerpo mínimo para enviar un mensaje.
type CreateMensajeRequest struct {
	Contenido string `json:"contenido" binding:"required" example:"Hola, tengo información sobre tu mascota."`
}
