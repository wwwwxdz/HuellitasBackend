package dto

import "time"

// ChatUltimoMensajeDTO representa una vista previa del último mensaje en un chat.
type ChatUltimoMensajeDTO struct {
	Contenido string    `json:"contenido"`
	CreadoEn  time.Time `json:"creado_en"`
	Leido     bool      `json:"leido"`
}



type ChatDTO struct {
	IDChat         string                `json:"id_chat"`
	CreadoEn       time.Time             `json:"creado_en"`
	UsuarioUno     UsuarioPublicoDTO     `json:"usuario_uno"`
	UsuarioDos     UsuarioPublicoDTO     `json:"usuario_dos"`
	UltimoMensaje  *ChatUltimoMensajeDTO `json:"ultimo_mensaje,omitempty"`
}
