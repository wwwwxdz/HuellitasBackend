package entity

import "time"

// Notificacion centraliza las alertas del sistema enviadas a los usuarios.
type Notificacion struct {
	IDNotificacion string     `gorm:"type:varchar(10);primaryKey" json:"id_notificacion"`
	IDUsuario      string     `gorm:"type:varchar(10);not null" json:"id_usuario"`
	Tipo           string     `gorm:"not null" json:"tipo"` // match | comentario | reclamo | moderacion
	Mensaje        string     `gorm:"not null" json:"mensaje"`
	EntidadTipo    string     `json:"entidad_tipo"`         // reporte | comentario | reclamo
	IDEntidad      string     `gorm:"type:varchar(10)" json:"id_entidad"`
	Leido          bool       `gorm:"default:false" json:"leido"`
	LeidoEn        *time.Time `json:"leido_en,omitempty"`
	CreadoEn       time.Time  `json:"creado_en"`

	// Relacion
	Usuario Usuario `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
}
