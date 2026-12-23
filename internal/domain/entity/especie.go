package entity

import "time"

type Especie struct {
	IDEspecie     string    `gorm:"type:uuid;primaryKey" json:"id_especie"`
	Nombre        string    `gorm:"not null;unique" json:"nombre"` // Perro, Gato, etc.
	IconoURL      string    `gorm:"column:icono_url;default:''" json:"icono_url,omitempty"`
	CreadoEn      time.Time `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"autoUpdateTime" json:"actualizado_en"`
}

func (Especie) TableName() string {
	return "especies"
}
