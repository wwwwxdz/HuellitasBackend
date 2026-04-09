package entity

import "time"

// ImagenComentario almacena las imágenes adjuntas a un comentario de reporte.
type ImagenComentario struct {
	IDImagenComentario string    `gorm:"type:varchar(10);primaryKey" json:"id_imagen_comentario"`
	IDComentario       string    `gorm:"type:varchar(10);not null" json:"id_comentario"`
	URL                string    `gorm:"not null" json:"url"`
	CreadoEn           time.Time `json:"creado_en"`

	// Relación
	Comentario ComentarioReporte `gorm:"foreignKey:IDComentario" json:"comentario,omitempty"`
}
