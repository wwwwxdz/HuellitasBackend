package dto

import (
	"mascotas/internal/domain/entity"
	"time"
)

type AmistadDTO struct {
	IDAmistad     string            `json:"id_amistad"`
	Estado        string            `json:"estado"`
	CreadoEn      time.Time         `json:"creado_en"`
	ActualizadoEn time.Time         `json:"actualizado_en"`
	Solicitante   UsuarioPublicoDTO `json:"solicitante"`
	Receptor      UsuarioPublicoDTO `json:"receptor"`
}

type EnviarSolicitudAmistadRequest struct {
	IDReceptor string `json:"id_receptor" binding:"required"`
}

func ToAmistadDTO(a entity.Amistad) AmistadDTO {
	return AmistadDTO{
		IDAmistad:     a.IDAmistad,
		Estado:        string(a.Estado),
		CreadoEn:      a.CreadoEn,
		ActualizadoEn: a.ActualizadoEn,
		Solicitante:   ToUsuarioPublicoDTO(a.Solicitante),
		Receptor:      ToUsuarioPublicoDTO(a.Receptor),
	}
}

func ToAmistadDTOList(amistades []entity.Amistad) []AmistadDTO {
	dtos := make([]AmistadDTO, len(amistades))
	for i, a := range amistades {
		dtos[i] = ToAmistadDTO(a)
	}
	return dtos
}
