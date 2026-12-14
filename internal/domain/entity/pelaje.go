package entity

import "time"

// Pelaje representa los tipos de pelaje de mascotas configurados en el maestro.
type Pelaje struct {
	IDPelaje      string    `gorm:"column:id_pelaje;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_pelaje"`
	Nombre        string    `gorm:"column:nombre;type:varchar(100);unique;not null" json:"nombre"`
	Slug          string    `gorm:"column:slug;type:varchar(50);unique;not null" json:"slug"`
	Descripcion   string    `gorm:"column:descripcion;type:text" json:"descripcion"`
	CreadoEn      time.Time `gorm:"column:creado_en;default:now()" json:"creado_en"`
	ActualizadoEn time.Time `gorm:"column:actualizado_en;default:now()" json:"actualizado_en"`
}

// TableName fuerza el nombre de la tabla en base de datos
func (Pelaje) TableName() string {
	return "pelajes"
}
