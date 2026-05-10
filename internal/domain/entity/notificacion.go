package entity

import "time"

// Notificacion centraliza las alertas del sistema enviadas a los usuarios.
type Notificacion struct {
	IDNotificacion string     `gorm:"type:text;primaryKey" json:"id_notificacion"`
	IDUsuario      string     `gorm:"type:text;not null" json:"id_usuario"` // Destinatario
	IDActor        string     `gorm:"type:text" json:"id_actor"`           // Quien dispara la acción (opcional para sist.)
	Tipo           string     `gorm:"not null" json:"tipo"`                       // LIKE | COMENTARIO | RESPUESTA | MATCH_IA | MODERACION
	Mensaje        string     `gorm:"not null" json:"mensaje"`
	EntidadTipo    string     `json:"entidad_tipo"`                               // REPORTE | COMENTARIO | DENUNCIA | USUARIO
	IDEntidad      string     `gorm:"type:text" json:"id_entidad"`         // ID del objeto relacionado
	Leido          bool       `gorm:"default:false" json:"leido"`
	LeidoEn        *time.Time `json:"leido_en,omitempty"`
	EstaEliminado  bool       `gorm:"default:false" json:"esta_eliminado"`
	CreadoEn       time.Time  `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Usuario Usuario `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Actor   Usuario `gorm:"foreignKey:IDActor;references:IDUsuario" json:"actor,omitempty"`
}
