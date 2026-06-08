package entity

import "time"

// Avistamiento representa un avistamiento reportado para una mascota perdida.
type Avistamiento struct {
	IDAvistamiento      string               `gorm:"column:id_avistamiento;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_avistamiento"`
	IDReporteMascota    string               `gorm:"column:id_reporte_mascota;type:uuid;not null" json:"id_reporte_mascota"`
	IDUsuarioInformante string               `gorm:"column:id_usuario_informante;type:uuid;not null" json:"id_usuario_informante"`
	Latitud             float64              `gorm:"column:latitud;type:numeric" json:"latitud"`
	Longitud            float64              `gorm:"column:longitud;type:numeric" json:"longitud"`
	Radio               float64              `gorm:"column:radio;type:numeric" json:"radio"`
	FechaAvistamiento   string               `gorm:"column:fecha_avistamiento" json:"fecha_avistamiento"`
	HoraAvistamiento    string               `gorm:"column:hora_avistamiento" json:"hora_avistamiento"`
	Ubicacion           string               `gorm:"column:ubicacion" json:"ubicacion"`
	Descripcion         string               `gorm:"column:descripcion" json:"descripcion"`
	Estado              int                  `gorm:"column:estado;default:2" json:"estado"` // 1=aceptado, 2=pendiente, 3=rechazado
	CreadoEn            time.Time            `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
	ActualizadoEn       time.Time            `gorm:"column:actualizado_en;autoUpdateTime" json:"actualizado_en"`

	// Relaciones
	UsuarioInformante Usuario              `gorm:"foreignKey:IDUsuarioInformante;references:IDUsuario" json:"usuario_informante,omitempty"`
	Imagenes          []ImagenAvistamiento `gorm:"foreignKey:IDAvistamiento;references:IDAvistamiento" json:"imagenes,omitempty"`
}

// TableName fuerza el nombre exacto de la tabla en base de datos
func (Avistamiento) TableName() string {
	return "avistamientos"
}
