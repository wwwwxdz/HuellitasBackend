package dto

import "time"

type MensajeDTO struct {
	IDMensaje   string            `json:"id_mensaje"`
	IDChat      string            `json:"id_chat"`
	Contenido   string            `json:"contenido"`
	Leido       bool              `json:"leido"`
	CreadoEn    time.Time         `json:"creado_en"`
	Remitente   UsuarioPublicoDTO `json:"remitente"`
}
