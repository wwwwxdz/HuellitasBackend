package entity

import "time"

// GuardadoReporte registra cuando un usuario guarda un reporte de mascota en sus marcadores (bookmarks).
type GuardadoReporte struct {
	IDUsuario        string    `gorm:"type:uuid;primaryKey;column:id_usuario" json:"id_usuario"`
	IDReporteMascota string    `gorm:"type:uuid;primaryKey;column:id_reporte_mascota" json:"id_reporte_mascota"`
	CreadoEn         time.Time `gorm:"autoCreateTime;column:creado_en" json:"creado_en"`

	// Relaciones
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
}

// TableName especifica el nombre de la tabla en base de datos.
func (GuardadoReporte) TableName() string {
	return "guardado_reportes"
}
