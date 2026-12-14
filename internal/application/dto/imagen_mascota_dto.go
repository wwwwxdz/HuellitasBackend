package dto

import "time"

type ImagenMascotaDTO struct {
	IDImagenMascota  string    `json:"id_imagen_mascota"`
	IDReporteMascota string    `json:"id_reporte_mascota"`
	URL              string    `json:"url"`
	EsPrincipal      bool      `json:"es_principal"`
	EmbeddingModelo  string    `json:"embedding_modelo,omitempty"`
	CreadoEn         time.Time `json:"creado_en"`
}
