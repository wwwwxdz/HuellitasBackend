package entity

import "time"

// Acciones válidas de moderación
const (
	AccionEliminarPublicacion = "eliminar_publicacion"
	AccionBanearUsuario       = "banear_usuario"
	AccionEliminarComentario  = "eliminar_comentario"
	AccionDesbanearUsuario    = "desbanear_usuario"
	AccionRestringirUsuario   = "restringir_usuario"
	AccionVerificarDNI        = "verificar_dni"
	AccionRevocarDNI          = "revocar_dni"
	AccionCambiarRol          = "cambiar_rol"
	AccionRevisarDenuncia     = "revisar_denuncia"
	AccionDescartarDenuncia   = "descartar_denuncia"
)

// Tipos de objetivo válidos
const (
	ObjetivoReporte    = "reporte"
	ObjetivoComentario = "comentario"
	ObjetivoUsuario    = "usuario"
	ObjetivoChat       = "chat"
)

// RegistroModeracion registra todas las acciones tomadas por los moderadores del sistema.
type RegistroModeracion struct {
	IDModeracion        string     `gorm:"type:uuid;primaryKey" json:"id_moderacion"`
	IDUsuarioModerador  string     `gorm:"type:uuid;not null" json:"id_usuario_moderador"`
	Accion              string     `gorm:"not null" json:"accion"`        // eliminar_publicacion | banear_usuario | eliminar_comentario | desbanear_usuario
	TipoObjetivo        string     `gorm:"not null" json:"tipo_objetivo"` // reporte | comentario | usuario
	IDObjetivo          string     `gorm:"type:uuid;not null" json:"id_objetivo"`
	NombreObjetivo      string     `gorm:"-" json:"nombre_objetivo,omitempty"`
	Razon               string     `gorm:"not null" json:"razon"`
	TipoRestriccion     string     `json:"tipo_restriccion,omitempty"` // comentario | publicacion | perfil
	DiasBaneado         *int       `gorm:"column:dias_baneado" json:"dias_baneado,omitempty"`
	Revertido           bool       `gorm:"default:false" json:"revertido"`
	IDUsuarioRevertidor *string    `gorm:"type:uuid" json:"id_usuario_revertidor,omitempty"`
	RevertidoEn         *time.Time `json:"revertido_en,omitempty"`
	CreadoEn            time.Time  `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Moderador  Usuario `gorm:"foreignKey:IDUsuarioModerador;references:IDUsuario" json:"moderador,omitempty"`
	Revertidor Usuario `gorm:"foreignKey:IDUsuarioRevertidor;references:IDUsuario" json:"revertidor,omitempty"`
}
