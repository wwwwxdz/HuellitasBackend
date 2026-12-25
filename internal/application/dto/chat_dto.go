package dto

import "time"

type ChatUltimoMensajeDTO struct {
	Contenido   string    `json:"contenido"`
	CreadoEn    time.Time `json:"creado_en"`
	Leido       bool      `json:"leido"`
	IDRemitente string    `json:"id_remitente"`
}



// UsuarioResumenDTO expone únicamente los datos públicos mínimos de un usuario
// en listados (chats, feed, tarjetas), evitando enviar campos vacíos o privados.
type UsuarioResumenDTO struct {
	IDUsuario  string `json:"id_usuario"`
	Nombre     string `json:"nombre"`
	FotoPerfil string `json:"foto_perfil"`
	Activo     bool   `json:"activo"`
}

type ChatDTO struct {
	IDChat          string                `json:"id_chat"`
	CreadoEn        time.Time             `json:"creado_en"`
	UsuarioUno      UsuarioResumenDTO     `json:"usuario_uno"`
	UsuarioDos      UsuarioResumenDTO     `json:"usuario_dos"`
	UltimoMensaje   *ChatUltimoMensajeDTO `json:"ultimo_mensaje,omitempty"`
	MensajesSinLeer int                   `json:"mensajes_sin_leer"`
}
