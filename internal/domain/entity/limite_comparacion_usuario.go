package entity

import "time"

// LimiteComparacionUsuario gestiona cuántas búsquedas o comparaciones puede hacer un usuario.
type LimiteComparacionUsuario struct {
	IDLimiteComparacion string    `gorm:"type:uuid;primaryKey" json:"id_limite_comparacion"`
	IDUsuario           string    `gorm:"type:varchar(10);uniqueIndex;not null" json:"id_usuario"`
	IntentosUsados      int       `gorm:"default:0" json:"intentos_usados"`
	IntentosMaximos     int       `gorm:"default:3" json:"intentos_maximos"` // sube si es pagado
	ActualizadoEn       time.Time `json:"actualizado_en"`

	// Relación
	Usuario Usuario `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
}
