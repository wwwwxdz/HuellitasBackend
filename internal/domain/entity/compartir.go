package entity

import "time"

// Compartir representa la relación de un usuario compartiendo un reporte en el feed (repost).
type Compartir struct {
	IDCompartido     string    `gorm:"column:id_compartido;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_compartido"`
	IDUsuario        string    `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	IDReporteMascota string    `gorm:"column:id_reporte_mascota;type:uuid;not null" json:"id_reporte_mascota"`
	CreadoEn         time.Time `gorm:"column:creado_en;default:now()" json:"creado_en"`

	// Relaciones opcionales
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
}

// TableName fuerza el nombre de la tabla en base de datos
func (Compartir) TableName() string {
	return "compartido_reportes"
}
