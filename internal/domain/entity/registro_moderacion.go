package entity

import "time"

// RegistroModeracion registra todas las acciones tomadas por los moderadores del sistema.
type RegistroModeracion struct {
	IDModeracion        string     `gorm:"type:varchar(10);primaryKey" json:"id_moderacion"`
	IDUsuarioModerador  string     `gorm:"type:varchar(10);not null" json:"id_usuario_moderador"`
	Accion             string     `gorm:"not null" json:"accion"` // eliminar_publicacion | banear_usuario | eliminar_comentario
	TipoObjetivo       string     `gorm:"not null" json:"tipo_objetivo"` // reporte | comentario | usuario
	IDObjetivo         string     `gorm:"type:varchar(10);not null" json:"id_objetivo"`
	Razon              string     `gorm:"not null" json:"razon"`
	Revertido          bool       `gorm:"default:false" json:"revertido"`
	IDUsuarioRevertidor *string    `gorm:"type:varchar(10)" json:"id_usuario_revertidor,omitempty"`
	RevertidoEn        *time.Time `json:"revertido_en,omitempty"`
	CreadoEn           time.Time  `json:"creado_en"`

	// Relaciones
	Moderador   Usuario `gorm:"foreignKey:IDUsuarioModerador" json:"moderador,omitempty"`
	Revertidor  Usuario `gorm:"foreignKey:IDUsuarioRevertidor" json:"revertidor,omitempty"`
}
