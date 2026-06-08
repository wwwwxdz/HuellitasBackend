package entity

import "time"

// TipoMensaje define los tipos de mensaje soportados.
const (
	TipoMensajeTexto        = "texto"
	TipoMensajeReporte      = "reporte"
	TipoMensajeAvistamiento = "avistamiento"
)

// Mensaje representa un mensaje dentro de un chat entre usuarios.
type Mensaje struct {
	IDMensaje          string    `gorm:"type:uuid;primaryKey" json:"id_mensaje"`
	IDChat             string    `gorm:"column:id_chat;type:uuid;not null" json:"id_chat"`
	IDRemitente        string    `gorm:"column:id_remitente;type:uuid;not null" json:"id_remitente"`
	Contenido          string    `gorm:"not null" json:"contenido"`
	Tipo               string    `gorm:"type:text;default:'texto'" json:"tipo"` // texto | reporte
	IDReporteMascota   *string   `gorm:"type:uuid" json:"id_reporte_mascota,omitempty"`
	Leido              bool      `gorm:"default:false" json:"leido"`
	CreadoEn           time.Time `json:"creado_en"`

	// Relaciones
	Chat           Chat           `gorm:"foreignKey:IDChat" json:"-"`
	Remitente      Usuario        `gorm:"foreignKey:IDRemitente" json:"remitente,omitempty"`
	ReporteMascota *ReporteMascota `gorm:"foreignKey:IDReporteMascota" json:"reporte_mascota,omitempty"`
}
