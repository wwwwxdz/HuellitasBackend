package entity

import "time"

// ComentarioReporte permite a los usuarios interactuar en los reportes de mascotas.
type ComentarioReporte struct {
	IDComentario      string     `gorm:"type:varchar(10);primaryKey" json:"id_comentario"`
	IDUsuario         string     `gorm:"type:varchar(10);not null" json:"id_usuario"`
	IDReporteMascota  string     `gorm:"type:varchar(10);not null" json:"id_reporte_mascota"`
	IDComentarioPadre *string    `gorm:"type:varchar(10)" json:"id_comentario_padre,omitempty"`
	Contenido         string     `gorm:"not null" json:"contenido"`
	EstaEliminado     bool       `gorm:"default:false" json:"esta_eliminado"`
	CreadoEn          time.Time  `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn     time.Time  `gorm:"autoUpdateTime" json:"actualizado_en"`

	// Relaciones
	Usuario        Usuario             `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	ReporteMascota ReporteMascota      `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
	Respuestas     []ComentarioReporte `gorm:"foreignKey:IDComentarioPadre" json:"respuestas,omitempty"`
	Imagenes       []ImagenComentario  `gorm:"foreignKey:IDComentario" json:"imagenes,omitempty"`
}
