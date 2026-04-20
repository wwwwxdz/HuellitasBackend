package entity

import (
	"time"

	"github.com/lib/pq"
)

// SolicitudDesbaneo gestiona las apelaciones de usuarios baneados del sistema.
type SolicitudDesbaneo struct {
	IDSolicitudDesbaneo string     `gorm:"column:id_solicitud_desbaneo;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_solicitud_desbaneo"`
	IDUsuario           string     `gorm:"column:id_usuario;type:varchar(10);not null" json:"id_usuario"`
	Mensaje             string         `gorm:"not null" json:"mensaje"`
	Imagenes            pq.StringArray `gorm:"type:text[]" json:"imagenes"`
	Estado              string         `gorm:"default:'pendiente'" json:"estado"` // pendiente | aceptado | rechazado
	Respuesta           *string    `json:"respuesta,omitempty"`
	IDUsuarioModerador  *string    `gorm:"column:id_usuario_moderador;type:varchar(10)" json:"id_usuario_moderador,omitempty"`
	RevisadoEn          *time.Time `json:"revisado_en,omitempty"`
	CreadoEn            time.Time  `json:"creado_en"`

	// Relaciones
	Usuario   Usuario  `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Moderador *Usuario `gorm:"foreignKey:IDUsuarioModerador;references:IDUsuario" json:"moderador,omitempty"`
}
