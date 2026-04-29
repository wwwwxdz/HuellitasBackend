package entity

import "time"

// UsuarioBloqueado gestiona la lista de usuarios bloqueados por otros usuarios.
type UsuarioBloqueado struct {
	IDUsuarioBloqueado    string    `gorm:"type:text;primaryKey" json:"id_usuario_bloqueado"`
	IDUsuarioQueBloquea   string    `gorm:"type:text;not null" json:"id_usuario_que_bloquea"`
	IDUsuarioQueEsBloqueado string  `gorm:"type:text;not null" json:"id_usuario_que_es_bloqueado"`
	Razon                 string    `json:"razon,omitempty"`
	DiasBaneado           *int      `gorm:"column:dias_baneado" json:"dias_baneado,omitempty"`
	CreadoEn              time.Time `json:"creado_en"`

	// Relaciones (dos FK al mismo modelo Usuario, diferenciadas por nombre)
	UsuarioQueBloquea     Usuario `gorm:"foreignKey:IDUsuarioQueBloquea" json:"usuario_que_bloquea,omitempty"`
	UsuarioQueEsBloqueado Usuario `gorm:"foreignKey:IDUsuarioQueEsBloqueado" json:"usuario_que_es_bloqueado,omitempty"`
}
