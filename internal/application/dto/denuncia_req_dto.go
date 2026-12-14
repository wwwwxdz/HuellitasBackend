package dto

// CrearDenunciaRequest es el body para crear una denuncia.
type CrearDenunciaRequest struct {
	TipoObjetivo string `json:"tipo_objetivo" binding:"required,oneof=reporte comentario perfil chat" example:"reporte"`
	IDObjetivo   string `json:"id_objetivo" binding:"required" example:"RPT0000001"`
	Motivo       string `json:"motivo" binding:"required,oneof=spam contenido_inapropiado informacion_falsa acoso otro" example:"spam"`
	Descripcion  string `json:"descripcion" example:"Este usuario está publicando contenido falso repetidamente"`
}

// UpdateEstadoDenunciaRequest es el body para que un moderador/admin actualice el estado de una denuncia.
type UpdateEstadoDenunciaRequest struct {
	Estado string `json:"estado" binding:"required,oneof=revisada descartada castigada" example:"revisada"`
}
