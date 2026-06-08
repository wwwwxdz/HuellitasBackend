package dto

import "time"

type ChatUltimoMensajeDTO struct {
	Contenido   string    `json:"contenido"`
	CreadoEn    time.Time `json:"creado_en"`
	Leido       bool      `json:"leido"`
	IDRemitente string    `json:"id_remitente"`
}



type ChatDTO struct {
	IDChat          string                `json:"id_chat"`
	CreadoEn        time.Time             `json:"creado_en"`
	UsuarioUno      UsuarioPublicoDTO     `json:"usuario_uno"`
	UsuarioDos      UsuarioPublicoDTO     `json:"usuario_dos"`
	UltimoMensaje   *ChatUltimoMensajeDTO `json:"ultimo_mensaje,omitempty"`
	MensajesSinLeer int                   `json:"mensajes_sin_leer"`
}
