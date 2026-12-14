package dto

import "time"

// IntentoComparacionDTO representa el resultado de una búsqueda por IA.
type IntentoComparacionDTO struct {
	IDIntentoComparacion string                     `json:"id_intento_comparacion"`
	ImagenSubida         string                     `json:"imagen_subida"`
	Estado               string                     `json:"estado"`
	CreadoEn             time.Time                  `json:"creado_en"`
	Usuario              UsuarioPublicoDTO          `json:"usuario"`
	Coincidencias        []CoincidenciaComparacionDTO `json:"coincidencias"`
}

// CoincidenciaComparacionDTO representa una mascota similar encontrada por la IA.
type CoincidenciaComparacionDTO struct {
	IDCoincidencia            string            `json:"id_coincidencia"`
	PuntajeSimilitud          float32           `json:"puntaje_similitud"`
	RevisadoPorUsuario        bool              `json:"revisado_por_usuario"`
	CreadoEn                  time.Time         `json:"creado_en"`
	ReporteMascotaCoincidente ReporteMascotaDTO `json:"reporte_mascota_coincidente"`
}
