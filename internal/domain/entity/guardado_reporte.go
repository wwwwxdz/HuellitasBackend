package entity

import "time"

// GuardadoReporte registra cuando un usuario guarda un reporte de mascota en sus marcadores (bookmarks),
// opcionalmente dentro de una colección personalizada.
type GuardadoReporte struct {
	IDUsuario        string    `gorm:"type:uuid;primaryKey;index:idx_guardado_reportes_id_usuario;column:id_usuario" json:"id_usuario"`
	IDReporteMascota string    `gorm:"type:uuid;primaryKey;column:id_reporte_mascota" json:"id_reporte_mascota"`
	IDColeccion      *string   `gorm:"type:uuid;index:idx_guardado_reportes_id_coleccion;column:id_coleccion" json:"id_coleccion,omitempty"`
	CreadoEn         time.Time `gorm:"autoCreateTime;column:creado_en" json:"creado_en"`

	// Relaciones
	Usuario        Usuario        `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
	Coleccion      *Coleccion     `gorm:"foreignKey:IDColeccion;references:IDColeccion" json:"coleccion,omitempty"`
}

// TableName especifica el nombre de la tabla en base de datos.
func (GuardadoReporte) TableName() string {
	return "guardado_reportes"
}
