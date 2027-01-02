package dto

import (
	"mascotas/internal/domain/entity"
	"time"
)

// NotificacionActorDTO expone únicamente los datos públicos del actor de una notificación.
type NotificacionActorDTO struct {
	IDUsuario  string `json:"id_usuario,omitempty"`
	Nombre     string `json:"nombre,omitempty"`
	FotoPerfil string `json:"foto_perfil,omitempty"`
}

// NotificacionDTO representa una notificación limpia y segura para HTTP y WebSocket.
type NotificacionDTO struct {
	IDNotificacion string                `json:"id_notificacion"`
	IDUsuario      string                `json:"id_usuario"`
	IDOrganizacion string                `json:"id_organizacion,omitempty"`
	IDActor        string                `json:"id_actor,omitempty"`
	Tipo           string                `json:"tipo"`
	Mensaje        string                `json:"mensaje"`
	EntidadTipo    string                `json:"entidad_tipo,omitempty"`
	IDEntidad      string                `json:"id_entidad,omitempty"`
	Leido          bool                  `json:"leido"`
	LeidoEn        *time.Time            `json:"leido_en,omitempty"`
	CreadoEn       time.Time             `json:"creado_en"`
	Actor          *NotificacionActorDTO `json:"actor,omitempty"`
	FotoMascota    string                `json:"foto_mascota,omitempty"`
}

func ToNotificacionDTO(n entity.Notificacion) NotificacionDTO {
	var idActor string
	if n.IDActor != nil {
		idActor = *n.IDActor
	}
	var idEntidad string
	if n.IDEntidad != nil {
		idEntidad = *n.IDEntidad
	}

	var actor *NotificacionActorDTO
	if idActor != "" || n.Actor.Nombre != "" || n.Actor.FotoPerfil != "" {
		actor = &NotificacionActorDTO{
			IDUsuario:  idActor,
			Nombre:     n.Actor.Nombre,
			FotoPerfil: n.Actor.FotoPerfil,
		}
		if actor.IDUsuario == "" {
			actor.IDUsuario = n.Actor.IDUsuario
		}
	}

	var idOrg string
	if n.IDOrganizacion != nil {
		idOrg = *n.IDOrganizacion
	}

	return NotificacionDTO{
		IDNotificacion: n.IDNotificacion,
		IDUsuario:      n.IDUsuario,
		IDOrganizacion: idOrg,
		IDActor:        idActor,
		Tipo:           n.Tipo,
		Mensaje:        n.Mensaje,
		EntidadTipo:    n.EntidadTipo,
		IDEntidad:      idEntidad,
		Leido:          n.Leido,
		LeidoEn:        n.LeidoEn,
		CreadoEn:       n.CreadoEn,
		Actor:          actor,
		FotoMascota:    n.FotoMascota,
	}
}

func ToNotificacionDTOList(notifs []entity.Notificacion) []NotificacionDTO {
	result := make([]NotificacionDTO, len(notifs))
	for i, n := range notifs {
		result[i] = ToNotificacionDTO(n)
	}
	return result
}
