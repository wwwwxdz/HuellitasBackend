package dto

import "time"

type MensajeDTO struct {
	IDMensaje               string                 `json:"id_mensaje"`
	IDChat                  string                 `json:"id_chat"`
	IDOrganizacionRemitente *string                `json:"id_organizacion_remitente,omitempty"`
	Contenido               string                 `json:"contenido"`
	Tipo                    string                 `json:"tipo"` // texto | reporte | avistamiento
	IDReporteMascota        *string                `json:"id_reporte_mascota,omitempty"`
	ReporteMascota          *ReporteMascotaCardDTO `json:"reporte_mascota,omitempty"`
	Leido                   bool                   `json:"leido"`
	CreadoEn                time.Time              `json:"creado_en"`
	Remitente               UsuarioResumenDTO      `json:"remitente"`
}
