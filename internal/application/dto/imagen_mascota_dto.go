package dto

import "time"

type ImagenMascotaDTO struct {
	IDImagenMascota  string    `json:"id_image_mascota"`
	URL              string    `json:"url"`
	EsPrincipal      bool      `json:"es_principal"`
	CreadoEn         time.Time `json:"creado_en"`
}
