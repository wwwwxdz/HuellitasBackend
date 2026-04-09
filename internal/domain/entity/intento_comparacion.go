package entity

import "time"

// IntentoComparacion representa una búsqueda de mascota por imagen realizada por un usuario.
type IntentoComparacion struct {
	IDIntentoComparacion string    `gorm:"type:varchar(10);primaryKey" json:"id_intento_comparacion"`
	IDUsuario            string    `gorm:"type:varchar(10);not null" json:"id_usuario"`
	ImagenSubida         string    `gorm:"not null" json:"imagen_subida"`
	Estado               string    `gorm:"default:'pendiente'" json:"estado"` // pendiente | procesando | completado | fallido
	CreadoEn             time.Time `json:"creado_en"`

	// Relaciones
	Usuario       Usuario                  `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
	Coincidencias []CoincidenciaComparacion `gorm:"foreignKey:IDIntento" json:"coincidencias,omitempty"`
}
