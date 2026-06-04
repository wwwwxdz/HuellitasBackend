package entity

import "time"

// Color representa los colores que se pueden asignar a las mascotas.
type Color struct {
	IDColor       string    `gorm:"column:id_color;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_color"`
	Nombre        string    `gorm:"column:nombre;type:varchar(50);unique;not null" json:"nombre"`
	Hex           string    `gorm:"column:hex;type:varchar(7);not null" json:"hex"`
	CreadoEn      time.Time `gorm:"column:creado_en;default:now()" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"column:actualizado_en;default:now()" json:"actualizado_en"`
}

// TableName fuerza el nombre de la tabla en base de datos
func (Color) TableName() string {
	return "colores"
}
