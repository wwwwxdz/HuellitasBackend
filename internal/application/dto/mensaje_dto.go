package dto

import "time"

type MensajeDTO struct {
	IDMensaje          string                         `json:"id_mensaje"`
	IDChat             string                         `json:"id_chat"`
	Contenido          string                         `json:"contenido"`
	Tipo               string                         `json:"tipo"` // texto | reporte
	IDReporteMascota   *string                        `json:"id_reporte_mascota,omitempty"`
	ReporteMascota     *ReporteMascotaSimplificadoDTO `json:"reporte_mascota,omitempty"`
	Leido              bool                           `json:"leido"`
	CreadoEn           time.Time                      `json:"creado_en"`
	Remitente          UsuarioPublicoDTO              `json:"remitente"`
}
