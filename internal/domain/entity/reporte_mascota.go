package entity

import (
	"encoding/json"
	"time"
)

// Estados del reporte
const (
	EstadoEncontrado = 1
	EstadoPerdido    = 2
	EstadoAvistado   = 3
	EstadoReunido    = 4
	EstadoAdopcion   = 5
)

// ReporteMascota representa el reporte de una mascota perdida, encontrada o avistada.
type ReporteMascota struct {
	IDReporteMascota  string          `gorm:"column:id_reporte_mascota;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_reporte_mascota"`
	IDUsuario         string          `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	IDOrganizacion    *string         `gorm:"column:id_organizacion;type:uuid" json:"id_organizacion,omitempty"`
	IDChat            *string         `gorm:"column:id_chat;type:uuid" json:"id_chat,omitempty"`
	IDEspecie         string          `gorm:"column:id_especie;type:uuid;not null" json:"id_especie"`
	IDRaza            string          `gorm:"column:id_raza;type:uuid;not null" json:"id_raza"`
	IDTamanio         *string         `gorm:"column:id_tamanio;type:uuid" json:"id_tamanio,omitempty"`
	IDPelaje          *string         `gorm:"column:id_pelaje;type:uuid" json:"id_pelaje,omitempty"`
	Nombre            string          `gorm:"column:nombre" json:"nombre"`
	Descripcion       string          `gorm:"column:descripcion" json:"descripcion"`
	Estado            int             `gorm:"column:estado;default:2" json:"estado"` // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion
	Latitud           float64         `gorm:"column:latitud;type:numeric" json:"latitud"`
	Longitud          float64         `gorm:"column:longitud;type:numeric" json:"longitud"`
	Radio             float64         `gorm:"column:radio;type:numeric" json:"radio"`
	FechaAvistamiento string          `gorm:"column:fecha_avistamiento" json:"fecha_avistamiento"`
	HoraAvistamiento  string          `gorm:"column:hora_avistamiento" json:"hora_avistamiento"`
	EstaArchivado     bool            `gorm:"column:esta_archivado;default:false" json:"esta_archivado"`
	Departamento      string          `gorm:"column:departamento;default:''" json:"departamento"`
	Provincia         string          `gorm:"column:provincia;default:''" json:"provincia"`
	Distrito          string          `gorm:"column:distrito;default:''" json:"distrito"`
	Caracteristicas   json.RawMessage `gorm:"column:caracteristicas;type:jsonb;not null" json:"caracteristicas" swaggertype:"object"`
	Collar            *bool           `gorm:"column:collar;default:false" json:"collar"`
	CollarColor       *string         `gorm:"column:collar_color" json:"collar_color"`
	Recompensa        *bool           `gorm:"column:recompensa;default:false" json:"recompensa"`
	MontoRecompensa   float64         `gorm:"column:monto_recompensa;type:numeric;default:0" json:"monto_recompensa"`
	CreadoEn            time.Time  `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
	ActualizadoEn       time.Time  `gorm:"column:actualizado_en;autoUpdateTime" json:"actualizado_en"`
	Eliminado           int        `gorm:"column:eliminado;default:0" json:"eliminado"`
	HistoriaReencuentro string     `gorm:"column:historia_reencuentro;default:''" json:"historia_reencuentro,omitempty"`
	FotoReencuentro     string     `gorm:"column:foto_reencuentro;default:''" json:"foto_reencuentro,omitempty"`
	ReunidoEn           *time.Time `gorm:"column:reunido_en" json:"reunido_en,omitempty"`
	ReunidoConAyudaApp  bool       `gorm:"column:reunido_con_ayuda_app;default:false" json:"reunido_con_ayuda_app"`
	IDUsuarioAyudante   *string    `gorm:"column:id_usuario_ayudante;type:uuid" json:"id_usuario_ayudante,omitempty"`
	IDAvistamientoClave *string    `gorm:"column:id_avistamiento_clave;type:uuid" json:"id_avistamiento_clave,omitempty"`

	// Ubicación física georreferenciada de PostGIS
	Ubicacion         *Point          `gorm:"column:ubicacion;type:geography(Point, 4326)" json:"ubicacion,omitempty"`
	
	// Dirección textual legible
	Direccion         string          `gorm:"column:direccion" json:"direccion"`

	// Relaciones
	Usuario       Usuario         `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Organizacion  *Organizacion   `gorm:"foreignKey:IDOrganizacion;references:IDOrganizacion" json:"organizacion,omitempty"`
	Chat          *Chat           `gorm:"foreignKey:IDChat;references:IDChat" json:"chat,omitempty"`
	Imagenes      []ImagenMascota `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"imagenes,omitempty"`
	Especie       Especie         `gorm:"foreignKey:IDEspecie;references:IDEspecie" json:"especie,omitempty"`
	Raza          Raza            `gorm:"foreignKey:IDRaza;references:IDRaza" json:"raza,omitempty"`
	Tamanio       *Tamanio        `gorm:"foreignKey:IDTamanio;references:IDTamanio" json:"tamanio,omitempty"`
	Pelaje        *Pelaje         `gorm:"foreignKey:IDPelaje;references:IDPelaje" json:"pelaje,omitempty"`
	Avistamientos []Avistamiento  `gorm:"foreignKey:IDReporteMascota;references:IDReporteMascota" json:"avistamientos,omitempty"`

	// Columnas de caché persistidas en base de datos
	TotalComentarios int             `gorm:"column:total_comentarios" json:"total_comentarios"`
	TotalLikes       int             `gorm:"column:total_likes" json:"total_likes"`
	TotalVistas      int             `gorm:"column:total_vistas" json:"total_vistas"`

	// Campos virtuales calculados (no columnas de DB)
	LikedPorUsuario  bool            `gorm:"-" json:"liked_por_usuario"`
	CompartidoPorID     *string   `gorm:"-" json:"compartido_por_id,omitempty"`
	CompartidoPorNombre *string   `gorm:"-" json:"compartido_por_nombre,omitempty"`
	CreadoEnFeed        time.Time `gorm:"-" json:"creado_en_feed,omitempty"`
	EstaCompartido      bool      `gorm:"-" json:"esta_compartido"`
	TotalCompartidos    int       `gorm:"-" json:"total_compartidos"`
}

// TableName fuerza el nombre exacto de la tabla en Supabase
func (ReporteMascota) TableName() string {
	return "reporte_mascotas"
}