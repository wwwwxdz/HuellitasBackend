package entity

import (
	"time"
)

type Usuario struct {
	IDUsuario     string      `gorm:"column:id_usuario;type:varchar(10);primaryKey" json:"id_usuario"`
	Nombre        string      `gorm:"not null" json:"nombre"`
	Email         string      `gorm:"not null;uniqueIndex" json:"email"`
	Telefono      string      `gorm:"not null" json:"telefono"`
	Password      string      `json:"-"`
	Departamento  string      `gorm:"not null;default:''" json:"departamento"`
	Provincia     string      `gorm:"not null;default:''" json:"provincia"`
	Distrito      string      `gorm:"not null;default:''" json:"distrito"`
	FotoPerfil    string      `json:"foto_perfil"`
	Bio           string      `json:"bio"`
	DNIVerificado bool        `gorm:"default:false" json:"dni_verificado"`
	Rol           string      `gorm:"default:'user'" json:"rol"` // user | moderator | admin
	Permisos      PermisoList `gorm:"type:jsonb;default:'[]'" json:"permisos"`
	EstaBaneado   bool        `gorm:"default:false" json:"esta_baneado"`
	UltimoLogin   *time.Time  `json:"ultimo_login"`
	UltimoPing    *time.Time  `json:"ultimo_ping"`
	RecoveryCode  string      `gorm:"column:recovery_code;type:varchar(6)" json:"-"`
	RecoveryExpires *time.Time `gorm:"column:recovery_expires" json:"-"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
}
