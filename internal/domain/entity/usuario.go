package entity

import (
	"time"
)

type Usuario struct {
	IDUsuario     string      `gorm:"column:id_usuario;type:uuid;primaryKey" json:"id_usuario"`
	Nombre        string      `gorm:"not null" json:"nombre"`
	Email         string      `gorm:"not null;uniqueIndex" json:"email"`
	Telefono      string      `gorm:"not null" json:"telefono"`
	Password      string      `json:"-"`
	Departamento  string      `gorm:"not null;default:''" json:"departamento"`
	Ciudad        string      `gorm:"not null;default:''" json:"ciudad"`
	Provincia     string      `gorm:"not null;default:''" json:"provincia"`
	Distrito      string      `gorm:"not null;default:''" json:"distrito"`
	FotoPerfil    string      `json:"foto_perfil"`
	FotoPortada   string      `gorm:"column:foto_portada;default:''" json:"foto_portada"`
	Bio           string      `json:"bio"`
	DNIVerificado bool        `gorm:"default:false" json:"dni_verificado"`
	IsVerificado  bool        `gorm:"column:is_verificado;default:false" json:"is_verificado"`
	IDRol         string      `gorm:"column:id_role;type:uuid" json:"id_role"`
	Role          *Role       `gorm:"foreignKey:IDRol" json:"role,omitempty"`
	Permisos      PermisoList `gorm:"type:jsonb;default:'[]'" json:"permisos"` // Permisos adicionales/específicos del usuario
	EstaBaneado   bool           `gorm:"default:false" json:"esta_baneado"`
	BaneadoHasta  *time.Time     `json:"baneado_hasta,omitempty"`
	Restricciones RestriccionesMap `gorm:"type:jsonb;default:'{}'" json:"restricciones"`
	UltimoLogin   *time.Time     `json:"ultimo_login"`
	UltimoPing    *time.Time  `gorm:"column:ultimo_ping" json:"ultimo_ping"`
	Ubicacion     *Point      `gorm:"type:geography(Point, 4326)" json:"ubicacion,omitempty"`
	Radio         *float64    `gorm:"type:numeric" json:"radio"`
	PreferenciasNotificacion PreferenciasNotificacion `gorm:"column:preferencias_notificacion;type:jsonb;default:'{}'" json:"preferencias_notificacion"`
	RecoveryCode  string      `gorm:"column:recovery_code;type:varchar(6)" json:"-"`
	RecoveryExpires *time.Time `gorm:"column:recovery_expires" json:"-"`
	FCMToken      string      `gorm:"column:fcm_token" json:"fcm_token"`
	UltimoCambioNombre *time.Time `gorm:"column:ultimo_cambio_nombre" json:"ultimo_cambio_nombre"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
	Activo        bool        `gorm:"-" json:"activo"` // Campo virtual calculado
	ReportesCreados    int64       `gorm:"-" json:"reportes_creados"`
	DenunciasHechas    int64       `gorm:"-" json:"denuncias_hechas"`
	DenunciasRecibidas  int64       `gorm:"-" json:"denuncias_recibidas"`
}

func (u *Usuario) HasPermission(vista, accion string) bool {
	// 1. Admin bypass (Los admins pueden hacer todo excepto si tienen una restricción específica)
	if u.Role != nil && u.Role.Slug == "admin" {
		return true
	}

	// 2. Verificar Restricciones (Baneos temporales)
	// Estas restricciones mandan sobre cualquier permiso
	if vista == "reportes" && u.Restricciones.IsRestricted("publicacion") {
		return false
	}
	if vista == "comentarios" && u.Restricciones.IsRestricted("comentario") {
		return false
	}
	if vista == "chat" && u.Restricciones.IsRestricted("chat") {
		return false
	}

	// 3. Verificar permisos manuales (específicos del usuario)
	if u.Permisos.HasPermission(vista, accion) {
		return true
	}

	// 4. Verificar permisos del Rol
	if u.Role != nil && u.Role.Permisos.HasPermission(vista, accion) {
		return true
	}

	return false
}

