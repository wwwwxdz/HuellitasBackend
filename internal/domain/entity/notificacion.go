package entity

import "time"

// Tipos estandarizados de notificación.
const (
	NotifTipoLike                = "LIKE"
	NotifTipoComentario          = "COMENTARIO"
	NotifTipoRespuesta           = "RESPUESTA"
	NotifTipoMencion             = "MENCION"
	NotifTipoMensaje             = "MENSAJE"
	NotifTipoCompartido          = "COMPARTIDO"
	NotifTipoAvistamiento        = "AVISTAMIENTO"
	NotifTipoAvistamientoCercano = "AVISTAMIENTO_CERCANO"
	NotifTipoReporteCercano      = "REPORTE_CERCANO"
	NotifTipoModeracion          = "MODERACION"
	NotifTipoMatchIA             = "MATCH_IA"
	NotifTipoRecordatorioReporte     = "RECORDATORIO_REPORTE"
	NotifTipoOrganizacion            = "ORGANIZACION"
	NotifTipoOrganizacionInvitacion  = "ORGANIZACION_INVITACION"
)

// Tipos estandarizados de entidad relacionada.
const (
	NotifEntidadReporte                 = "REPORTE"
	NotifEntidadComentario              = "COMENTARIO"
	NotifEntidadChat                    = "CHAT"
	NotifEntidadDenuncia                = "DENUNCIA"
	NotifEntidadUsuario                 = "USUARIO"
	NotifEntidadOrganizacion            = "ORGANIZACION"
	NotifEntidadOrganizacionInvitacion  = "ORGANIZACION_INVITACION"
)

// Prioridades de entrega push (FCM).
const (
	NotifPrioridadAlta   = "high"
	NotifPrioridadNormal = "normal"
)

// Notificacion centraliza las alertas del sistema enviadas a los usuarios.
type Notificacion struct {
	IDNotificacion string     `gorm:"type:uuid;primaryKey" json:"id_notificacion"`
	IDUsuario      string     `gorm:"type:uuid;not null" json:"id_usuario"` // Destinatario (o creador de org si id_organizacion != NULL)
	IDOrganizacion *string    `gorm:"column:id_organizacion;type:uuid" json:"id_organizacion,omitempty"`
	IDActor        *string    `gorm:"type:uuid" json:"id_actor,omitempty"` // Quien dispara la acción (NULL para sistema)
	Tipo           string     `gorm:"not null" json:"tipo"`
	Mensaje        string     `gorm:"not null" json:"mensaje"`
	EntidadTipo    string     `json:"entidad_tipo"`
	IDEntidad      *string    `gorm:"type:uuid" json:"id_entidad,omitempty"`
	Leido          bool       `gorm:"default:false" json:"leido"`
	LeidoEn        *time.Time `json:"leido_en,omitempty"`
	EstaEliminado  bool       `gorm:"default:false" json:"esta_eliminado"`
	CreadoEn       time.Time  `gorm:"autoCreateTime" json:"creado_en"`

	// Relaciones
	Usuario     Usuario `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	Actor       Usuario `gorm:"foreignKey:IDActor;references:IDUsuario" json:"actor,omitempty"`
	FotoMascota string  `gorm:"-" json:"foto_mascota,omitempty"`
}

// NotificacionPrioridad determina la prioridad push según la urgencia del evento.
func NotificacionPrioridad(tipo string) string {
	switch tipo {
	case NotifTipoReporteCercano, NotifTipoAvistamiento, NotifTipoAvistamientoCercano,
		NotifTipoMensaje, NotifTipoModeracion, NotifTipoMatchIA, NotifTipoOrganizacion,
		NotifTipoOrganizacionInvitacion:
		return NotifPrioridadAlta
	default:
		return NotifPrioridadNormal
	}
}

// NotificacionTituloPush devuelve un título claro y consistente para cada tipo de notificación.
func NotificacionTituloPush(tipo string) string {
	switch tipo {
	case NotifTipoReporteCercano:
		return "🚨 ¡Reporte cerca de ti!"
	case NotifTipoAvistamiento:
		return "👁️ ¡Nuevo avistamiento!"
	case NotifTipoAvistamientoCercano:
		return "📍 ¡Avistamiento cerca de tu zona!"
	case NotifTipoComentario:
		return "💬 Nuevo comentario"
	case NotifTipoRespuesta:
		return "↩️ Nueva respuesta"
	case NotifTipoLike:
		return "❤️ ¡Nuevo me gusta!"
	case NotifTipoCompartido:
		return "🔁 Compartieron tu reporte"
	case NotifTipoMencion:
		return "📢 Te mencionaron"
	case NotifTipoMensaje:
		return "✉️ Nuevo mensaje"
	case NotifTipoModeracion:
		return "🛡️ Aviso de moderación"
	case NotifTipoMatchIA:
		return "✨ ¡Posible coincidencia IA!"
	case NotifTipoRecordatorioReporte:
		return "🐾 ¿Alguna novedad con tu reporte?"
	case NotifTipoOrganizacion:
		return "🏥 Actualización de tu organización"
	case NotifTipoOrganizacionInvitacion:
		return "🤝 Invitación a una organización"
	default:
		return "🐾 Huellitas al Rescate"
	}
}
