package entity

import "time"

// LikeReporte registra cuando un usuario da like a un reporte de mascota.
// Un usuario solo puede dar like una vez por reporte.
type LikeReporte struct {
	IDLike           string    `gorm:"column:id_like;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_like,omitempty"`
	IDUsuario        string    `gorm:"type:uuid;not null" json:"id_usuario"`
	IDOrganizacion   *string   `gorm:"column:id_organizacion;type:uuid" json:"id_organizacion,omitempty"`
	IDReporteMascota string    `gorm:"type:uuid;not null" json:"id_reporte_mascota"`
	CreadoEn         time.Time `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
}
