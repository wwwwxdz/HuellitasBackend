package entity

import "time"

type Role struct {
	IDRole        string      `gorm:"column:id_role;type:text;primaryKey" json:"id_role"`
	Nombre        string      `gorm:"not null;unique" json:"nombre"`
	Slug          string      `gorm:"not null;unique" json:"slug"` // admin, moderator, user, etc.
	Color         string      `gorm:"type:varchar(20);default:'#6366f1'" json:"color"`
	Descripcion   string      `json:"descripcion"`
	Permisos      PermisoList `gorm:"type:jsonb;default:'[]'" json:"permisos"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
}
