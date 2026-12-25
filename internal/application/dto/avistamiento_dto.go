package dto

import (
	"time"
)

// CreateAvistamientoRequest representa el payload recibido para reportar un avistamiento.
type CreateAvistamientoRequest struct {
	Latitud           float64  `json:"latitud"`
	Longitud          float64  `json:"longitud"`
	Radio             float64  `json:"radio"`
	FechaAvistamiento string   `json:"fecha_avistamiento" binding:"required"`
	HoraAvistamiento  string   `json:"hora_avistamiento"`
	Ubicacion         string   `json:"ubicacion"`
	Descripcion       string   `json:"descripcion"`
	Imagenes          []string `json:"imagenes"`
}

// UpdateAvistamientoEstadoRequest representa la solicitud para cambiar el estado de un avistamiento.
type UpdateAvistamientoEstadoRequest struct {
	Estado int `json:"estado" binding:"required,oneof=1 2 3"` // 1=aceptado, 2=pendiente, 3=rechazado
}

// ImagenAvistamientoDTO representa los datos de una imagen asociada al avistamiento.
type ImagenAvistamientoDTO struct {
	IDImagenAvistamiento string    `json:"id_imagen_avistamiento"`
	URL                  string    `json:"url"`
	CreadoEn             time.Time `json:"creado_en"`
}

// AvistamientoDTO representa los datos de respuesta de un avistamiento.
type AvistamientoDTO struct {
	IDAvistamiento      string                  `json:"id_avistamiento"`
	IDReporteMascota    string                  `json:"id_reporte_mascota"`
	IDUsuarioInformante string                  `json:"id_usuario_informante"`
	Latitud             float64                 `json:"latitud"`
	Longitud            float64                 `json:"longitud"`
	Radio               float64                 `json:"radio"`
	FechaAvistamiento   string                  `json:"fecha_avistamiento"`
	HoraAvistamiento    string                  `json:"hora_avistamiento"`
	Ubicacion           string                  `json:"ubicacion"`
	Descripcion         string                  `json:"descripcion"`
	Estado              int                     `json:"estado"`
	CreadoEn            time.Time               `json:"creado_en"`
	ActualizadoEn       time.Time               `json:"actualizado_en"`
	UsuarioInformante   *UsuarioResumenDTO      `json:"usuario_informante,omitempty"`
	Imagenes            []ImagenAvistamientoDTO `json:"imagenes,omitempty"`
}
