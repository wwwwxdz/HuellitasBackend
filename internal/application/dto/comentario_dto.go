package dto

import (
	"mascotas/internal/domain/entity"
	"time"
)

type ComentarioDTO struct {
	IDComentario      string           `json:"id_comentario"`
	IDReporteMascota  string           `json:"id_reporte_mascota"`
	IDComentarioPadre *string          `json:"id_comentario_padre,omitempty"`
	Contenido         string           `json:"contenido"`
	CreadoEn          time.Time        `json:"creado_en"`
	Usuario           UsuarioPublicoDTO `json:"usuario"`
	Respuestas        []ComentarioDTO  `json:"respuestas,omitempty"`
}

func ToComentarioDTO(c entity.ComentarioReporte) ComentarioDTO {
	respuestas := make([]ComentarioDTO, len(c.Respuestas))
	for i, r := range c.Respuestas {
		respuestas[i] = ToComentarioDTO(r)
	}

	return ComentarioDTO{
		IDComentario:      c.IDComentario,
		IDReporteMascota:  c.IDReporteMascota,
		IDComentarioPadre: c.IDComentarioPadre,
		Contenido:         c.Contenido,
		CreadoEn:          c.CreadoEn,
		Usuario:           ToUsuarioPublicoDTO(c.Usuario),
		Respuestas:        respuestas,
	}
}

func ToComentarioDTOList(comentarios []entity.ComentarioReporte) []ComentarioDTO {
	dtos := make([]ComentarioDTO, len(comentarios))
	for i, c := range comentarios {
		dtos[i] = ToComentarioDTO(c)
	}
	return dtos
}
