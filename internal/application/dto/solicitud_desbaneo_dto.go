package dto

import (
	"errors"
	"mascotas/internal/domain/entity"
)

// Request para crear una solicitud de desbaneo
type CreateSolicitudDesbaNeoRequest struct {
	Mensaje  string   `json:"mensaje" binding:"required"`
	Imagenes []string `json:"imagenes"`
}

// ResolverSolicitudDesbaNeoRequest para resolver (aceptar/rechazar) una solicitud
type ResolverSolicitudDesbaNeoRequest struct {
	Estado    interface{} `json:"estado" binding:"required"`
	Respuesta string      `json:"respuesta"`
}

// EstadoNormalizado convierte cualquier formato a "aceptado" o "rechazado"
func (r *ResolverSolicitudDesbaNeoRequest) EstadoNormalizado() (string, error) {
	switch v := r.Estado.(type) {
	case string:
		switch v {
		case "aceptado", "aprobada", "aprobado":
			return "aceptado", nil
		case "rechazado", "rechazada":
			return "rechazado", nil
		}
	case float64: // JSON numbers come as float64
		switch int(v) {
		case 1:
			return "aceptado", nil
		case 0:
			return "rechazado", nil
		}
	}
	return "", errors.New("estado inválido, usa 1/0 o aceptado/rechazado")
}

// DTO público de respuesta
type SolicitudDesbaNeoDTO struct {
	IDSolicitudDesbaneo string           `json:"id_solicitud_desbaneo"`
	IDUsuario           string           `json:"id_usuario"`
	Mensaje             string           `json:"mensaje"`
	Imagenes            []string         `json:"imagenes"`
	Estado              string           `json:"estado"`
	Respuesta           *string          `json:"respuesta,omitempty"`
	RevisadoEn          *string          `json:"revisado_en,omitempty"`
	CreadoEn            string           `json:"creado_en"`
	Usuario             *UsuarioPublicoDTO `json:"usuario,omitempty"`
	Moderador           *UsuarioPublicoDTO `json:"moderador,omitempty"`
}

func ToSolicitudDesbaNeoDTO(s entity.SolicitudDesbaneo) SolicitudDesbaNeoDTO {
	dto := SolicitudDesbaNeoDTO{
		IDSolicitudDesbaneo: s.IDSolicitudDesbaneo,
		IDUsuario:           s.IDUsuario,
		Mensaje:             s.Mensaje,
		Imagenes:            []string(s.Imagenes),
		Estado:              s.Estado,
		Respuesta:           s.Respuesta,
		CreadoEn:            s.CreadoEn.Format("Jan 02, 2006 15:04"),
	}
	if s.RevisadoEn != nil {
		t := s.RevisadoEn.Format("Jan 02, 2006 15:04")
		dto.RevisadoEn = &t
	}
	if s.Usuario.IDUsuario != "" {
		u := ToUsuarioPublicoDTO(s.Usuario)
		dto.Usuario = &u
	}
	if s.Moderador != nil && s.Moderador.IDUsuario != "" {
		m := ToUsuarioPublicoDTO(*s.Moderador)
		dto.Moderador = &m
	}
	return dto
}
