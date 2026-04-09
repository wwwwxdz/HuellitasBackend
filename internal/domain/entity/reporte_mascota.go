package entity

import "time"

// ReporteMascota representa el reporte de una mascota perdida, encontrada o avistada.
type ReporteMascota struct {
	IDReporteMascota          string    `gorm:"type:varchar(10);primaryKey" json:"id_reporte_mascota"`
	IDUsuario                 string    `gorm:"type:varchar(10);not null" json:"id_usuario"`
	IDChat                    *string   `gorm:"type:varchar(10)" json:"id_chat,omitempty"`
	Tipo                      string    `gorm:"not null" json:"tipo"`                      // perdido | encontrado | avistado
	Raza                      string    `json:"raza"`
	Nombre                    string    `json:"nombre"`
	Sexo                      string    `json:"sexo"`                                       // H | M
	Tamanio                   string    `json:"tamanio"`
	Color                     string    `json:"color"`
	ColorSecundario           string    `json:"color_secundario"`
	Pelo                      string    `json:"pelo"`
	CaracteristicasEspeciales string    `json:"caracteristicas_especiales"`
	Descripcion               string    `json:"descripcion"`
	Estado                    string    `gorm:"default:'perdido'" json:"estado"`            // perdido | encontrado | avistado
	Latitud                   float64   `json:"latitud"`
	Longitud                  float64   `json:"longitud"`
	FechaAvistamiento         string    `json:"fecha_avistamiento"`
	HoraAvistamiento          string    `json:"hora_avistamiento"`
	EstaArchivado             bool      `gorm:"default:false" json:"esta_archivado"`
	CreadoEn                  time.Time `json:"creado_en"`
	ActualizadoEn             time.Time `json:"actualizado_en"`

	// Relaciones
	Usuario  Usuario         `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Chat     *Chat           `gorm:"foreignKey:IDChat;references:IDChat" json:"chat,omitempty"`
	Imagenes []ImagenMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"imagenes,omitempty"`
}
