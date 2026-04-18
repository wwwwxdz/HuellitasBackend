package entity

import "time"

// LikeReporte registra cuando un usuario da like a un reporte de mascota.
// Un usuario solo puede dar like una vez por reporte.
type LikeReporte struct {
	IDUsuario        string    `gorm:"type:varchar(10);primaryKey" json:"id_usuario"`
	IDReporteMascota string    `gorm:"type:varchar(10);primaryKey" json:"id_reporte_mascota"`
	CreadoEn         time.Time `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
}
