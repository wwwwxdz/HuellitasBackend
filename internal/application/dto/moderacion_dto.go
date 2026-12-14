package dto

import "time"

// RegistroModeracionDTO es la respuesta pública de un registro de moderación.
type RegistroModeracionDTO struct {
	IDModeracion        string             `json:"id_moderacion"`
	IDUsuarioModerador  string             `json:"id_usuario_moderador"`
	Moderador           UsuarioPublicoDTO  `json:"moderador"`
	Accion              string             `json:"accion"`
	TipoObjetivo        string             `json:"tipo_objetivo"`
	IDObjetivo          string             `json:"id_objetivo"`
	NombreObjetivo      string             `json:"nombre_objetivo,omitempty"`
	Razon               string             `json:"razon"`
	TipoRestriccion     string             `json:"tipo_restriccion,omitempty"`
	DiasBaneado         *int               `json:"dias_baneado,omitempty"`
	Revertido           bool               `json:"revertido"`
	IDUsuarioRevertidor *string            `json:"id_usuario_revertidor,omitempty"`
	Revertidor          *UsuarioPublicoDTO `json:"revertidor,omitempty"`
	RevertidoEn         *time.Time         `json:"revertido_en,omitempty"`
	CreadoEn            time.Time          `json:"creado_en"`
}

// ModeracionListResponse es la respuesta paginada de registros de moderación.
type ModeracionListResponse struct {
	Data  []RegistroModeracionDTO `json:"data"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
}
