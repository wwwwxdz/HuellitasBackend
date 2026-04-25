package entity

import (
	"time"
)

type Usuario struct {
	IDUsuario     string      `gorm:"column:id_usuario;type:text;primaryKey" json:"id_usuario"`
	Nombre        string      `gorm:"not null" json:"nombre"`
	Email         string      `gorm:"not null;uniqueIndex" json:"email"`
	Telefono      string      `gorm:"not null" json:"telefono"`
	Password      string      `json:"-"`
	Departamento  string      `gorm:"not null;default:''" json:"departamento"`
	Ciudad        string      `gorm:"not null;default:''" json:"ciudad"`
	Provincia     string      `gorm:"not null;default:''" json:"provincia"`
	Distrito      string      `gorm:"not null;default:''" json:"distrito"`
	FotoPerfil    string      `json:"foto_perfil"`
	Bio           string      `json:"bio"`
	DNIVerificado bool        `gorm:"default:false" json:"dni_verificado"`
	IDRol         string      `gorm:"column:id_rol;type:text" json:"id_rol"`
	Role          *Role       `gorm:"foreignKey:IDRol" json:"role,omitempty"`
	Rol           string      `gorm:"default:'user'" json:"rol"` // Mantener para compatibilidad por ahora (slug)
	Permisos      PermisoList `gorm:"type:jsonb;default:'[]'" json:"permisos"` // Permisos adicionales/específicos del usuario
	EstaBaneado   bool        `gorm:"default:false" json:"esta_baneado"`
	BaneadoHasta  *time.Time  `json:"baneado_hasta,omitempty"`
	UltimoLogin   *time.Time  `json:"ultimo_login"`
	UltimoPing    *time.Time  `json:"ultimo_ping"`
	RecoveryCode  string      `gorm:"column:recovery_code;type:varchar(6)" json:"-"`
	RecoveryExpires *time.Time `gorm:"column:recovery_expires" json:"-"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
}
