package entity

import (
	"encoding/json"
	"time"
)

// RegistroUso almacena la bitácora de acciones realizadas por los usuarios.
type RegistroUso struct {
	IDRegistroUso string    `gorm:"type:uuid;primaryKey" json:"id_registro_uso"`
	IDUsuario     string    `gorm:"type:uuid;not null" json:"id_usuario"`
	Accion        string    `gorm:"not null" json:"accion"` // comparar | publicar | editar | eliminar
	EntidadTipo   string    `json:"entidad_tipo"`           // reporte | comparacion | comentario
	IDEntidad     string    `gorm:"type:uuid" json:"id_entidad"`
	IP            string          `json:"ip"`
	Metadata      json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"metadata" swaggertype:"object"`
	CreadoEn      time.Time       `json:"creado_en"`

	// Relación
	Usuario Usuario `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
}
