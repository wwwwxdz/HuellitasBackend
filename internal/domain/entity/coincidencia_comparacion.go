package entity

import "time"

// CoincidenciaComparacion registra un posible "match" entre reportes de mascotas.
type CoincidenciaComparacion struct {
	IDCoincidencia             string    `gorm:"type:uuid;primaryKey" json:"id_coincidencia"`
	IDIntento                  string    `gorm:"type:uuid;not null" json:"id_intento"`
	IDReporteMascotaCoincidente string   `gorm:"type:uuid;not null" json:"id_reporte_mascota_coincidente"`
	PuntajeSimilitud           float32   `json:"puntaje_similitud"`
	RevisadoPorUsuario         bool      `gorm:"default:false" json:"revisado_por_usuario"`
	CreadoEn                   time.Time `json:"creado_en"`

	// Relaciones
	Intento        IntentoComparacion `gorm:"foreignKey:IDIntento" json:"intento,omitempty"`
	ReporteMascota ReporteMascota     `gorm:"foreignKey:IDReporteMascotaCoincidente" json:"reporte_mascota_coincidente,omitempty"`
}
