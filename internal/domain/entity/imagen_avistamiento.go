package entity

import "time"

// ImagenAvistamiento representa las imágenes asociadas a un reporte de avistamiento.
type ImagenAvistamiento struct {
	IDImagenAvistamiento string    `gorm:"column:id_imagen_avistamiento;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_imagen_avistamiento"`
	IDAvistamiento       string    `gorm:"column:id_avistamiento;type:uuid;not null" json:"id_avistamiento"`
	URL                  string    `gorm:"column:url;not null" json:"url"`
	CreadoEn             time.Time `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
}

// TableName fuerza el nombre exacto de la tabla en base de datos
func (ImagenAvistamiento) TableName() string {
	return "imagen_avistamientos"
}
