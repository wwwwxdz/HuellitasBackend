package entity

import "time"

// LikeComentario registra cuando un usuario da like a un comentario.
type LikeComentario struct {
	IDUsuario    string    `gorm:"type:varchar(10);primaryKey" json:"id_usuario"`
	IDComentario string    `gorm:"type:varchar(10);primaryKey" json:"id_comentario"`
	CreadoEn     time.Time `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Usuario    Usuario            `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"-"`
	Comentario ComentarioReporte  `gorm:"foreignKey:IDComentario;references:IDComentario" json:"-"`
}
