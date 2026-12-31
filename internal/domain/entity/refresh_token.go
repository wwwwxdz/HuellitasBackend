package entity

import "time"

// RefreshToken almacena el hash SHA-256 de los tokens de renovación persistentes (30 días).
type RefreshToken struct {
	IDRefreshToken string    `gorm:"column:id_refresh_token;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_refresh_token"`
	IDUsuario      string    `gorm:"column:id_usuario;type:uuid;not null;index" json:"id_usuario"`
	TokenHash      string    `gorm:"column:token_hash;type:varchar(64);not null;uniqueIndex" json:"-"`
	ExpiraEn       time.Time `gorm:"column:expira_en;not null" json:"expira_en"`
	Revocado       bool      `gorm:"column:revocado;not null;default:false" json:"revocado"`
	CreadoEn       time.Time `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}
