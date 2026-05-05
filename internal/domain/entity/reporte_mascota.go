package entity

import "time"

// Estados del reporte
const (
	EstadoEncontrado = 1
	EstadoPerdido    = 2
	EstadoAvistado   = 3
	EstadoReunido    = 4
)

// ReporteMascota representa el reporte de una mascota perdida, encontrada o avistada.
type ReporteMascota struct {
	IDReporteMascota          string    `gorm:"type:text;primaryKey" json:"id_reporte_mascota"`
	IDUsuario                 string    `gorm:"type:text;not null" json:"id_usuario"`
	IDChat                    *string   `gorm:"type:text" json:"id_chat,omitempty"`
	Tipo                      string    `gorm:"not null" json:"tipo"`
	Raza                      string    `json:"raza"`
	Nombre                    string    `json:"nombre"`
	Sexo                      string    `json:"sexo"` // H | M
	Tamanio                   string    `json:"tamanio"`
	Color                     string    `json:"color"`
	ColorSecundario           string    `json:"color_secundario"`
	Pelo                      string    `json:"pelo"`
	CaracteristicasEspeciales string    `json:"caracteristicas_especiales"`
	Descripcion               string    `json:"descripcion"`
	Estado                    int       `gorm:"default:2" json:"estado"` // 1=encontrado 2=perdido 3=avistado 4=reunido
	Latitud                   float64   `json:"latitud"`
	Longitud                  float64   `json:"longitud"`
	Radio                     float64   `json:"radio"`
	FechaAvistamiento         string    `json:"fecha_avistamiento"`
	HoraAvistamiento          string    `json:"hora_avistamiento"`
	EstaArchivado             bool      `gorm:"default:false" json:"esta_archivado"`
	CreadoEn                  time.Time `gorm:"autoCreateTime" json:"creado_en"`
	ActualizadoEn             time.Time `gorm:"autoUpdateTime" json:"actualizado_en"`
	Ubicacion                 string    `json:"ubicacion"`
	Departamento              string    `gorm:"not null;default:''" json:"departamento"`
	Provincia                 string    `gorm:"not null;default:''" json:"provincia"`
	Distrito                  string    `gorm:"not null;default:''" json:"distrito"`

	// Relaciones
	Usuario  Usuario         `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Chat     *Chat           `gorm:"foreignKey:IDChat;references:IDChat" json:"chat,omitempty"`
	Imagenes []ImagenMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"imagenes,omitempty"`

	// Campos calculados (no columnas de DB)
	TotalComentarios int  `gorm:"-" json:"total_comentarios"`
	TotalLikes       int  `gorm:"-" json:"total_likes"`
	LikedPorUsuario  bool `gorm:"-" json:"liked_por_usuario"`
}

// TableName fuerza el nombre exacto de la tabla en Supabase
func (ReporteMascota) TableName() string {
	return "reporte_mascotas"
}
