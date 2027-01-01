package entity

import "time"

// ComentarioReporte permite a los usuarios interactuar en los reportes de mascotas.
type ComentarioReporte struct {
	IDComentario      string     `gorm:"type:uuid;primaryKey" json:"id_comentario"`
	IDUsuario         string     `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	IDOrganizacion    *string    `gorm:"column:id_organizacion;type:uuid" json:"id_organizacion,omitempty"`
	IDReporteMascota  string     `gorm:"type:uuid;not null" json:"id_reporte_mascota"`
	IDComentarioPadre *string    `gorm:"type:uuid" json:"id_comentario_padre,omitempty"`
	Contenido         string     `gorm:"not null" json:"contenido"`
	EstaEliminado     bool       `gorm:"default:false" json:"esta_eliminado"`
	CreadoEn          time.Time  `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn     time.Time  `gorm:"autoUpdateTime" json:"actualizado_en"`

	// Relaciones
	Usuario        Usuario             `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Organizacion   *Organizacion       `gorm:"foreignKey:IDOrganizacion;references:IDOrganizacion" json:"organizacion,omitempty"`
	ReporteMascota ReporteMascota      `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"reporte_mascota,omitempty"`
	Respuestas     []ComentarioReporte `gorm:"foreignKey:IDComentarioPadre" json:"respuestas,omitempty"`
	Imagenes       []ImagenComentario  `gorm:"foreignKey:IDComentario" json:"imagenes,omitempty"`
	// Campos calculados dinámicamente
	TotalLikes int  `gorm:"->;<-:false;column:total_likes" json:"total_likes"`
	IsLiked    bool `gorm:"->;<-:false;column:is_liked"    json:"is_liked"`
}
