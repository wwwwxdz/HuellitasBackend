package dto

type CreateNotificacionRequest struct {
	IDUsuario   string `json:"id_usuario" binding:"required"`
	Tipo        string `json:"tipo" binding:"required" example:"comentario"`
	Mensaje     string `json:"mensaje" binding:"required" example:"Alguien comentó tu reporte"`
	EntidadTipo string `json:"entidad_tipo" example:"reporte"`
	EntidadID   string `json:"entidad_id" example:"uuid-del-reporte"`
}
