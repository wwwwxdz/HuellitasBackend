package entity

import "time"

type Especie struct {
	IDEspecie     string    `gorm:"type:uuid;primaryKey" json:"id_especie"`
	Nombre        string    `gorm:"not null;unique" json:"nombre"` // Perro, Gato, etc.
	CreadoEn      time.Time `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"autoUpdateTime" json:"actualizado_en"`
}

func (Especie) TableName() string {
	return "especies"
}
