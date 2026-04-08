package entity

import "time"

// Mensaje representa un mensaje dentro de un chat entre usuarios.
type Mensaje struct {
	IDMensaje   string    `gorm:"type:uuid;primaryKey" json:"id_mensaje"`
	IDChat      string    `gorm:"type:uuid;not null" json:"id_chat"`
	IDRemitente string    `gorm:"type:uuid;not null" json:"id_remitente"`
	Contenido   string    `gorm:"not null" json:"contenido"`
	Leido       bool      `gorm:"default:false" json:"leido"`
	CreadoEn    time.Time `json:"creado_en"`

	// Relaciones
	Chat      Chat    `gorm:"foreignKey:IDChat" json:"chat,omitempty"`
	Remitente Usuario `gorm:"foreignKey:IDRemitente" json:"remitente,omitempty"`
}
