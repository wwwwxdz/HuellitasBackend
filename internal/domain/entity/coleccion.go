package entity

import "time"

// Coleccion representa una carpeta/lista creada por un usuario para organizar reportes guardados.
type Coleccion struct {
	IDColeccion   string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid();column:id_coleccion" json:"id_coleccion"`
	IDUsuario     string    `gorm:"type:uuid;not null;index:idx_colecciones_id_usuario;uniqueIndex:colecciones_usuario_nombre_unique;column:id_usuario" json:"id_usuario"`
	Nombre        string    `gorm:"type:varchar(100);not null;uniqueIndex:colecciones_usuario_nombre_unique;column:nombre" json:"nombre"`
	Descripcion   *string   `gorm:"type:text;column:descripcion" json:"descripcion,omitempty"`
	EsPrivada     bool      `gorm:"not null;default:true;column:es_privada" json:"es_privada"`
	CreadoEn      time.Time `gorm:"autoCreateTime;column:creado_en" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"autoUpdateTime;column:actualizado_en" json:"actualizado_en"`

	// Campos calculados (no persistidos en BD)
	TotalReportes int64  `gorm:"-" json:"total_reportes"`
	PortadaURL    string `gorm:"-" json:"portada_url,omitempty"`

	// Relaciones
	Usuario Usuario `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
}

// TableName especifica el nombre de la tabla en base de datos.
func (Coleccion) TableName() string {
	return "colecciones"
}
