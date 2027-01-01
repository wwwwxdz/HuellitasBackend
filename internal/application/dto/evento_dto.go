package dto

import (
	"encoding/json"
	"mascotas/internal/domain/entity"
	"time"
)

type CreateEventoOrganizacionRequest struct {
	Tipo             string   `json:"tipo" binding:"required"`
	Titulo           string   `json:"titulo" binding:"required"`
	Descripcion      string   `json:"descripcion"`
	ImagenURL        string   `json:"imagen_url" binding:"required"`
	FechaInicio      string   `json:"fecha_inicio" binding:"required"` // RFC3339
	FechaFin         *string  `json:"fecha_fin"`                       // RFC3339 opcional
	EsGratuito       bool     `json:"es_gratuito"`
	CostoReferencial float64  `json:"costo_referencial"`
	CuposTotales     *int     `json:"cupos_totales"`
	URLInscripcion   string   `json:"url_inscripcion"`
	WhatsAppInfo     string   `json:"whatsapp_info"`
	Direccion        string   `json:"direccion"`
	Departamento     string   `json:"departamento"`
	Distrito         string   `json:"distrito"`
	Latitud          *float64 `json:"latitud"`
	Longitud         *float64 `json:"longitud"`
}

type UpdateEventoOrganizacionRequest struct {
	Tipo             *string  `json:"tipo"`
	Titulo           *string  `json:"titulo"`
	Descripcion      *string  `json:"descripcion"`
	ImagenURL        *string  `json:"imagen_url"`
	FechaInicio      *string  `json:"fecha_inicio"`
	FechaFin         *string  `json:"fecha_fin"`
	EsGratuito       *bool    `json:"es_gratuito"`
	CostoReferencial *float64 `json:"costo_referencial"`
	CuposTotales     *int     `json:"cupos_totales"`
	URLInscripcion   *string  `json:"url_inscripcion"`
	WhatsAppInfo     *string  `json:"whatsapp_info"`
	Direccion        *string  `json:"direccion"`
	Departamento     *string  `json:"departamento"`
	Distrito         *string  `json:"distrito"`
	Latitud          *float64 `json:"latitud"`
	Longitud         *float64 `json:"longitud"`
	Estado           *string  `json:"estado"`
}

type AdminUpdateEventoEstadoRequest struct {
	Estado string `json:"estado" binding:"required"` // publicado | finalizado | cancelado
	Motivo string `json:"motivo"`
}

type HistorialEventoDTO struct {
	IDHistorialEvento string             `json:"id_historial_evento"`
	IDEvento          string             `json:"id_evento"`
	Origen            string             `json:"origen"` // organizacion | moderacion
	Accion            string             `json:"accion"` // creado | editado | estado | eliminado
	Cambios           json.RawMessage    `json:"cambios" swaggertype:"object"`
	CreadoEn          time.Time          `json:"creado_en"`
	ActorNombre       string             `json:"actor_nombre"`
	Usuario           *UsuarioResumenDTO `json:"usuario,omitempty"` // solo expuesto a miembros o staff
}

type OrganizacionResumenDTO struct {
	IDOrganizacion string `json:"id_organizacion"`
	Nombre         string `json:"nombre"`
	Slug           string `json:"slug"`
	Tipo           string `json:"tipo"`
	LogoURL        string `json:"logo_url"`
	Verificada     bool   `json:"verificada"`
	UbicacionTexto string `json:"ubicacion_texto"`
}

type EventoOrganizacionDTO struct {
	IDEvento         string                  `json:"id_evento"`
	IDOrganizacion   string                  `json:"id_organizacion"`
	IDUsuarioAutor   string                  `json:"id_usuario_autor"`
	Tipo             string                  `json:"tipo"`
	Titulo           string                  `json:"titulo"`
	Descripcion      string                  `json:"descripcion"`
	ImagenURL        string                  `json:"imagen_url"`
	FechaInicio      time.Time               `json:"fecha_inicio"`
	FechaFin         *time.Time              `json:"fecha_fin,omitempty"`
	EsGratuito       bool                    `json:"es_gratuito"`
	CostoReferencial float64                 `json:"costo_referencial"`
	CuposTotales     *int                    `json:"cupos_totales,omitempty"`
	URLInscripcion   string                  `json:"url_inscripcion"`
	WhatsAppInfo     string                  `json:"whatsapp_info"`
	Direccion        string                  `json:"direccion"`
	Departamento     string                  `json:"departamento"`
	Distrito         string                  `json:"distrito"`
	Latitud          *float64                `json:"latitud,omitempty"`
	Longitud         *float64                `json:"longitud,omitempty"`
	Estado           string                  `json:"estado"`
	EditadoEn        *time.Time              `json:"editado_en,omitempty"`
	Eliminado        int                     `json:"eliminado"`
	CreadoEn         time.Time               `json:"creado_en"`
	ActualizadoEn    time.Time               `json:"actualizado_en"`
	Organizacion     *OrganizacionResumenDTO `json:"organizacion,omitempty"`
}

type EventosPaginatedDTO struct {
	Data  []EventoOrganizacionDTO `json:"data"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
}

func ToEventoOrganizacionDTO(e *entity.EventoOrganizacion) EventoOrganizacionDTO {
	res := EventoOrganizacionDTO{
		IDEvento:         e.IDEvento,
		IDOrganizacion:   e.IDOrganizacion,
		IDUsuarioAutor:   e.IDUsuarioAutor,
		Tipo:             e.Tipo,
		Titulo:           e.Titulo,
		Descripcion:      e.Descripcion,
		ImagenURL:        e.ImagenURL,
		FechaInicio:      e.FechaInicio,
		FechaFin:         e.FechaFin,
		EsGratuito:       e.EsGratuito,
		CostoReferencial: e.CostoReferencial,
		CuposTotales:     e.CuposTotales,
		URLInscripcion:   e.URLInscripcion,
		WhatsAppInfo:     e.WhatsAppInfo,
		Direccion:        e.Direccion,
		Departamento:     e.Departamento,
		Distrito:         e.Distrito,
		Latitud:          e.Latitud,
		Longitud:         e.Longitud,
		Estado:           e.Estado,
		EditadoEn:        e.EditadoEn,
		Eliminado:        e.Eliminado,
		CreadoEn:         e.CreadoEn,
		ActualizadoEn:    e.ActualizadoEn,
	}
	if e.Organizacion != nil && e.Organizacion.IDOrganizacion != "" {
		res.Organizacion = &OrganizacionResumenDTO{
			IDOrganizacion: e.Organizacion.IDOrganizacion,
			Nombre:         e.Organizacion.Nombre,
			Slug:           e.Organizacion.Slug,
			Tipo:           e.Organizacion.Tipo,
			LogoURL:        e.Organizacion.LogoURL,
			Verificada:     e.Organizacion.Verificada,
			UbicacionTexto: e.Organizacion.UbicacionTexto,
		}
	}
	return res
}

func ToHistorialEventoDTO(h *entity.HistorialEventoOrganizacion, orgNombre string, includeUserDetail bool) HistorialEventoDTO {
	actorNombre := orgNombre
	if h.Origen == "moderacion" {
		actorNombre = "Equipo de Moderación"
	} else if actorNombre == "" {
		actorNombre = "Organizador"
	}

	res := HistorialEventoDTO{
		IDHistorialEvento: h.IDHistorialEvento,
		IDEvento:          h.IDEvento,
		Origen:            h.Origen,
		Accion:            h.Accion,
		Cambios:           h.Cambios,
		CreadoEn:          h.CreadoEn,
		ActorNombre:       actorNombre,
	}

	if includeUserDetail && h.Usuario != nil && h.Usuario.IDUsuario != "" {
		res.Usuario = &UsuarioResumenDTO{
			IDUsuario:  h.Usuario.IDUsuario,
			Nombre:     h.Usuario.Nombre,
			FotoPerfil: h.Usuario.FotoPerfil,
			Activo:     h.Usuario.Activo,
		}
	}
	return res
}
