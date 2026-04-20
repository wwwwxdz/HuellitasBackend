package entity

import "time"

// RegistroUso almacena la bitácora de acciones realizadas por los usuarios.
type RegistroUso struct {
	IDRegistroUso string    `gorm:"type:uuid;primaryKey" json:"id_registro_uso"`
	IDUsuario     string    `gorm:"type:varchar(10);not null" json:"id_usuario"`
	Accion        string    `gorm:"not null" json:"accion"` // comparar | publicar | editar | eliminar
	EntidadTipo   string    `json:"entidad_tipo"`           // reporte | comparacion | comentario
	IDEntidad     string    `gorm:"type:varchar(10)" json:"id_entidad"`
	IP            string    `json:"ip"`
	CreadoEn      time.Time `json:"creado_en"`

	// Relación
	Usuario Usuario `gorm:"foreignKey:IDUsuario" json:"usuario,omitempty"`
}
