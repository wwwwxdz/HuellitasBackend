package entity

import "time"

// Chat representa una conversación privada entre dos usuarios o entre un ciudadano y una organización.
type Chat struct {
	IDChat          string    `gorm:"column:id_chat;type:uuid;primaryKey" json:"id_chat"`
	IDUsuarioUno    string    `gorm:"column:id_usuario_uno;type:uuid;not null" json:"id_usuario_uno"`
	IDUsuarioDos    string    `gorm:"column:id_usuario_dos;type:uuid;not null" json:"id_usuario_dos"`
	IDOrganizacion  *string   `gorm:"column:id_organizacion;type:uuid" json:"id_organizacion,omitempty"`
	OcultoPorUno    bool      `gorm:"default:false" json:"oculto_por_uno"`
	OcultoPorDos    bool      `gorm:"default:false" json:"oculto_por_dos"`
	OcultoPorOrg    bool      `gorm:"column:oculto_por_org;default:false" json:"oculto_por_org"`
	CreadoEn        time.Time `json:"creado_en"`
	MensajesSinLeer int       `gorm:"-" json:"mensajes_sin_leer"`

	// Relaciones
	UsuarioUno   Usuario       `gorm:"foreignKey:IDUsuarioUno" json:"usuario_uno,omitempty"`
	UsuarioDos   Usuario       `gorm:"foreignKey:IDUsuarioDos" json:"usuario_dos,omitempty"`
	Organizacion *Organizacion `gorm:"foreignKey:IDOrganizacion;references:IDOrganizacion" json:"organizacion,omitempty"`
	Mensajes     []Mensaje     `gorm:"foreignKey:IDChat" json:"-"`
}
