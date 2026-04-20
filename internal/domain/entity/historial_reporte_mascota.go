package entity

import "time"

// HistorialReporteMascota registra cada cambio realizado en un reporte de mascota.
type HistorialReporteMascota struct {
	IDHistorialReporte string    `gorm:"type:uuid;primaryKey" json:"id_historial_reporte"`
	IDReporteMascota   string    `gorm:"type:varchar(10);not null" json:"id_reporte_mascota"`
	CampoModificado    string    `gorm:"not null" json:"campo_modificado"`
	ValorAnterior      string    `json:"valor_anterior"`
	ValorNuevo         string    `json:"valor_nuevo"`
	IDUsuario          string    `gorm:"type:varchar(10);not null" json:"id_usuario_modificador"`
	ModificadoEn       time.Time `json:"modificado_en"`

	// Relaciones
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota" json:"reporte_mascota,omitempty"`
	Usuario   Usuario `gorm:"foreignKey:IDUsuario" json:"usuario_modificador,omitempty"`
}
