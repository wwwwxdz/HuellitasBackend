package entity

import "time"

type CodigoRegistro struct {
	Email     string    `gorm:"primaryKey;type:varchar(255)" json:"email"`
	Codigo    string    `gorm:"type:varchar(6);not null" json:"codigo"`
	ExpiraEn  time.Time `gorm:"not null" json:"expira_en"`
	CreadoEn  time.Time `gorm:"default:now()" json:"creado_en"`
}

// TableName especifica el nombre de la tabla en base de datos
func (CodigoRegistro) TableName() string {
	return "codigos_registro"
}
