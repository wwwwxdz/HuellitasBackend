package dto

// CreateMensajeRequest define el cuerpo para enviar un mensaje.
type CreateMensajeRequest struct {
	Contenido        string  `json:"contenido" example:"Hola, tengo información sobre tu mascota."`
	Tipo             string  `json:"tipo" binding:"omitempty,oneof=texto reporte" example:"texto"` // texto | reporte
	IDReporteMascota *string `json:"id_reporte_mascota,omitempty" example:"RPT0000001"`
}
