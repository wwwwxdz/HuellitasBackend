package entity

import "time"

type EstadoAmistad string

const (
	EstadoAmistadPendiente EstadoAmistad = "pendiente"
	EstadoAmistadAceptada  EstadoAmistad = "aceptada"
	EstadoAmistadRechazada EstadoAmistad = "rechazada"
)

type Amistad struct {
	IDAmistad     string        `gorm:"column:id_amistad;type:uuid;primaryKey" json:"id_amistad"`
	IDSolicitante string        `gorm:"column:id_solicitante;type:uuid;not null"                  json:"id_solicitante"`
	IDReceptor    string        `gorm:"column:id_receptor;type:uuid;not null"                     json:"id_receptor"`
	Estado        EstadoAmistad `gorm:"column:estado;type:text;default:'pendiente'"               json:"estado"`
	CreadoEn      time.Time     `gorm:"column:creado_en;autoCreateTime"                                  json:"creado_en"`
	ActualizadoEn time.Time     `gorm:"column:actualizado_en;autoUpdateTime"                             json:"actualizado_en"`

	Solicitante Usuario `gorm:"foreignKey:IDSolicitante;references:IDUsuario" json:"solicitante,omitempty"`
	Receptor    Usuario `gorm:"foreignKey:IDReceptor;references:IDUsuario"    json:"receptor,omitempty"`
}
