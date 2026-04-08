package entity

import "time"

// ImagenMascota almacena las imágenes asociadas a un reporte de mascota.
type ImagenMascota struct {
	IDImagenMascota  string    `gorm:"type:uuid;primaryKey" json:"id_imagen_mascota"`
	IDReporteMascota string    `gorm:"type:uuid;not null" json:"id_reporte_mascota"`
	URL              string    `gorm:"not null" json:"url"`
	EsPrincipal      bool      `gorm:"default:false" json:"es_principal"`
	Embedding        []float32 `gorm:"type:vector" json:"embedding,omitempty"`
	EmbeddingModelo  string    `json:"embedding_modelo,omitempty"`
	CreadoEn         time.Time `json:"creado_en"`

	// Relación
	ReporteMascota ReporteMascota `gorm:"foreignKey:IDReporteMascota" json:"reporte_mascota,omitempty"`
}