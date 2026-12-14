package dto

import "time"

type BanearUsuarioRequest struct {
	Razon string `json:"razon" binding:"required" example:"Incumplimiento de las normas de la comunidad."`
}

type BloquearUsuarioRequest struct {
	Razon string `json:"razon" example:"El usuario es spammer."`
}

// AccionModeracionRequest es el body para ejecutar una acción de moderación.
type AccionModeracionRequest struct {
	Accion          string     `json:"accion" binding:"required,oneof=eliminar_publicacion banear_usuario eliminar_comentario desbanear_usuario restringir_usuario" example:"banear_usuario"`
	TipoObjetivo    string     `json:"tipo_objetivo" binding:"required,oneof=reporte comentario usuario" example:"usuario"`
	IDObjetivo      string     `json:"id_objetivo" binding:"required" example:"USR0000010"`
	Razon           string     `json:"razon" binding:"required" example:"Publicó contenido inapropiado repetidamente"`
	BaneadoHasta    *time.Time `json:"baneado_hasta,omitempty" example:"2023-12-31T23:59:59Z"`
	DiasBaneado     *int       `json:"dias_baneado,omitempty" example:"5"`
	TipoRestriccion string     `json:"tipo_restriccion,omitempty" example:"comentario"`
}

// RevertirModeracionRequest es el body para revertir una acción de moderación.
type RevertirModeracionRequest struct {
	Razon string `json:"razon" binding:"required" example:"La acción fue tomada por error"`
}

