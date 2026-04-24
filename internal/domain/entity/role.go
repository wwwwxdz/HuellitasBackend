package entity

import "time"

type Role struct {
	IDRole        string      `gorm:"column:id_role;type:varchar(10);primaryKey" json:"id_role"`
	Nombre        string      `gorm:"not null;unique" json:"nombre"`
	Slug          string      `gorm:"not null;unique" json:"slug"` // admin, moderator, user, etc.
	Descripcion   string      `json:"descripcion"`
	Permisos      PermisoList `gorm:"type:jsonb;default:'[]'" json:"permisos"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
}
