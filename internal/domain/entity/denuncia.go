package entity

import "time"

// Tipos de objetivo para denuncias
const (
	DenunciaObjetivoReporte    = "reporte"
	DenunciaObjetivoComentario = "comentario"
	DenunciaObjetivoPerfil     = "perfil"
	DenunciaObjetivoChat       = "chat"
)

// Estados de la denuncia
const (
	DenunciaPendiente  = "pendiente"
	DenunciaCastigada  = "castigada"
	DenunciaRevisada   = "revisada"
	DenunciaDescartada = "descartada"
)

// Denuncia representa una denuncia realizada por un usuario sobre un reporte, comentario o perfil.
type Denuncia struct {
	IDDenuncia    string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id_denuncia"`
	IDDenunciante string     `gorm:"type:uuid;not null" json:"id_denunciante"`
	TipoObjetivo  string     `gorm:"not null" json:"tipo_objetivo"` // reporte | comentario | perfil
	IDObjetivo    string     `gorm:"type:uuid;not null" json:"id_objetivo"`
	Motivo        string     `gorm:"not null" json:"motivo"` // spam | contenido_inapropiado | informacion_falsa | acoso | otro
	Descripcion   string     `json:"descripcion"`
	Estado        string     `gorm:"default:'pendiente'" json:"estado"` // pendiente | revisada | descartada
	CreadoEn      time.Time  `gorm:"autoCreateTime" json:"creado_en"`
	RevisadoEn    *time.Time `json:"revisado_en,omitempty"`

	// Relaciones
	Denunciante Usuario `gorm:"foreignKey:IDDenunciante;references:IDUsuario" json:"denunciante,omitempty"`

	// Campos virtuales (no persistidos en DB)
	ObjetivoNombre        string `gorm:"-" json:"objetivo_nombre,omitempty"`
	ObjetivoImagen        string `gorm:"-" json:"objetivo_imagen,omitempty"`
	ObjetivoUsuarioID     string `gorm:"-" json:"objetivo_usuario_id,omitempty"`
	ObjetivoUsuarioNombre string `gorm:"-" json:"objetivo_usuario_nombre,omitempty"`
}
