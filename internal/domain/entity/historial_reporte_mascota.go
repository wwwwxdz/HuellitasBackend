package entity

import (
	"encoding/json"
	"time"
)

// HistorialReporteMascota registra cada cambio realizado en un reporte de mascota.
type HistorialReporteMascota struct {
	IDHistorialReporte string          `gorm:"type:uuid;primaryKey" json:"id_historial_reporte"`
	IDReporteMascota   string          `gorm:"type:uuid;not null;index" json:"id_reporte_mascota"`
	Snapshot           json.RawMessage `gorm:"type:jsonb" json:"snapshot"`  // TODO el reporte en ese momento
	Cambios            json.RawMessage `gorm:"type:jsonb" json:"cambios"`   // SOLO lo modificado: {campo: {anterior, nuevo}}
	IDUsuario          string          `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario_modificador"`
	ModificadoEn       time.Time       `gorm:"autoCreateTime" json:"modificado_en"`

	// Relaciones
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota" json:"reporte_mascota,omitempty"`
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario" json:"usuario_modificador,omitempty"`
}
