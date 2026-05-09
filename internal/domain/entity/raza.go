package entity

import "time"

type Raza struct {
	IDRaza        string    `gorm:"type:uuid;primaryKey" json:"id_raza"`
	IDEspecie     string    `gorm:"type:uuid;not null" json:"id_especie"`
	Nombre        string    `gorm:"not null" json:"nombre"` // Pitbull, Persa, etc.
	CreadoEn      time.Time `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"autoUpdateTime" json:"actualizado_en"`

	// Relación
	Especie Especie `gorm:"foreignKey:IDEspecie;references:IDEspecie" json:"especie,omitempty"`
}

func (Raza) TableName() string {
	return "razas"
}
