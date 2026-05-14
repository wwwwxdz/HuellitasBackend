package entity

import (
	"time"

	"gorm.io/datatypes"
)

// Estados del reporte
const (
	EstadoEncontrado = 1
	EstadoPerdido    = 2
	EstadoAvistado   = 3
	EstadoReunido    = 4
)

// ReporteMascota representa el reporte de una mascota perdida, encontrada o avistada.
type ReporteMascota struct {
	IDReporteMascota          string    `gorm:"type:uuid;primaryKey" json:"id_reporte_mascota"`
	IDUsuario                 string    `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	IDChat                    *string   `gorm:"column:id_chat;type:uuid" json:"id_chat,omitempty"`
	IDEspecie                 string         `gorm:"type:uuid;not null" json:"id_especie"`
	IDRaza                    string         `gorm:"type:uuid;not null" json:"id_raza"`
	Nombre                    string         `json:"nombre"`
	Caracteristicas           datatypes.JSON `gorm:"type:jsonb;not null" json:"caracteristicas"`
	Descripcion               string         `json:"descripcion"`
	Estado                    int       `gorm:"default:2" json:"estado"` // 1=encontrado 2=perdido 3=avistado 4=reunido
	Ubicacion                 *Point    `gorm:"type:geography(Point, 4326)" json:"ubicacion,omitempty"`
	Direccion                 string    `json:"direccion"`
	Radio                     float64   `json:"radio"`
	FechaAvistamiento         string    `json:"fecha_avistamiento"`
	HoraAvistamiento          string    `json:"hora_avistamiento"`
	EstaArchivado             bool      `gorm:"default:false" json:"esta_archivado"`
	CreadoEn                  time.Time `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn             time.Time `gorm:"autoUpdateTime" json:"actualizado_en"`
	Departamento              string    `gorm:"not null;default:''" json:"departamento"`
	Provincia                 string    `gorm:"not null;default:''" json:"provincia"`
	Distrito                  string    `gorm:"not null;default:''" json:"distrito"`

	// Relaciones
	Usuario  Usuario         `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Especie  Especie         `gorm:"foreignKey:IDEspecie;references:IDEspecie" json:"especie,omitempty"`
	Raza     Raza            `gorm:"foreignKey:IDRaza;references:IDRaza" json:"raza,omitempty"`
	Chat     *Chat           `gorm:"foreignKey:IDChat;references:IDChat" json:"chat,omitempty"`
	Imagenes []ImagenMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"imagenes,omitempty"`

	// Campos de conteo (mapeados a la DB para performance y escalabilidad)
	TotalComentarios int  `gorm:"column:total_comentarios;default:0" json:"total_comentarios"`
	TotalLikes       int  `gorm:"column:total_likes;default:0"       json:"total_likes"`
	LikedPorUsuario  bool `gorm:"-" json:"liked_por_usuario"`
}

// TableName fuerza el nombre exacto de la tabla en Supabase
func (ReporteMascota) TableName() string {
	return "reporte_mascotas"
}
