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
	Usuario           UsuarioMencionDTO `json:"usuario"`
	Respuestas        []ComentarioDTO  `json:"respuestas,omitempty"`
	TotalLikes        int              `json:"total_likes"`
	IsLiked           bool             `json:"is_liked"`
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
		Usuario:           ToUsuarioMencionDTO(c.Usuario),
		Respuestas:        respuestas,
		TotalLikes:        c.TotalLikes,
		IsLiked:           c.IsLiked,
	}
}

func ToComentarioDTOList(comentarios []entity.ComentarioReporte) []ComentarioDTO {
	dtos := make([]ComentarioDTO, len(comentarios))
	for i, c := range comentarios {
		dtos[i] = ToComentarioDTO(c)
	}
	return dtos
}
