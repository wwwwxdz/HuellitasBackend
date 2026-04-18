package entity

import (
	"time"

	"github.com/lib/pq"
)

// SolicitudDesbaneo gestiona las apelaciones de usuarios baneados del sistema.
type SolicitudDesbaneo struct {
	IDSolicitudDesbaneo string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id_solicitud_desbaneo"`
	IDUsuario           string         `gorm:"type:varchar(10);not null" json:"id_usuario"`
	Mensaje             string         `gorm:"not null" json:"mensaje"`
	Imagenes            pq.StringArray `gorm:"type:text[];default:'{}'" json:"imagenes"`
	Estado              string         `gorm:"default:'pendiente'" json:"estado"` // pendiente | aceptado | rechazado
	Respuesta           *string        `json:"respuesta,omitempty"`
	IDUsuarioModerador  *string        `gorm:"type:varchar(10)" json:"id_usuario_moderador,omitempty"`
	RevisadoEn          *time.Time     `json:"revisado_en,omitempty"`
	CreadoEn            time.Time      `json:"creado_en"`

	// Relaciones
	Usuario   Usuario  `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
	Moderador *Usuario `gorm:"foreignKey:IDUsuarioModerador" json:"moderador,omitempty"`
}
