package dto

import "time"

// CreateColeccionRequest define los datos para crear una colección de guardados.
type CreateColeccionRequest struct {
	Nombre      string  `json:"nombre" binding:"required,min=1,max=100"`
	Descripcion *string `json:"descripcion,omitempty"`
	EsPrivada   *bool   `json:"es_privada,omitempty"`
}

// UpdateColeccionRequest define los datos opcionales para actualizar una colección.
type UpdateColeccionRequest struct {
	Nombre      *string `json:"nombre,omitempty" binding:"omitempty,min=1,max=100"`
	Descripcion *string `json:"descripcion,omitempty"`
	EsPrivada   *bool   `json:"es_privada,omitempty"`
}

// GuardarReporteRequest define el cuerpo opcional al guardar un reporte o moverlo de colección.
type GuardarReporteRequest struct {
	IDColeccion *string `json:"id_coleccion,omitempty"`
}

// MoverGuardadoRequest define el destino al mover un reporte guardado a otra colección (o quitarlo de colección con null).
type MoverGuardadoRequest struct {
	IDColeccion *string `json:"id_coleccion"`
}

// ColeccionDTO representa una colección devuelta por la API.
type ColeccionDTO struct {
	IDColeccion   string    `json:"id_coleccion"`
	IDUsuario     string    `json:"id_usuario"`
	Nombre        string    `json:"nombre"`
	Descripcion   *string   `json:"descripcion,omitempty"`
	EsPrivada     bool      `json:"es_privada"`
	TotalReportes int64     `json:"total_reportes"`
	PortadaURL    string    `json:"portada_url,omitempty"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

// GuardadoReporteDTO representa un reporte guardado junto con su colección opcional y datos simplificados del reporte.
type GuardadoReporteDTO struct {
	IDUsuario        string                        `json:"id_usuario"`
	IDReporteMascota string                        `json:"id_reporte_mascota"`
	IDColeccion      *string                       `json:"id_coleccion,omitempty"`
	NombreColeccion  string                        `json:"nombre_coleccion,omitempty"`
	CreadoEn         time.Time                     `json:"creado_en"`
	ReporteMascota   ReporteMascotaSimplificadoDTO `json:"reporte_mascota"`
}

// GuardadoReporteCardDTO versión ligera de guardado para listados rápidos (?view=card).
type GuardadoReporteCardDTO struct {
	IDUsuario        string                `json:"id_usuario"`
	IDReporteMascota string                `json:"id_reporte_mascota"`
	IDColeccion      *string               `json:"id_coleccion,omitempty"`
	NombreColeccion  string                `json:"nombre_coleccion,omitempty"`
	CreadoEn         time.Time             `json:"creado_en"`
	ReporteMascota   ReporteMascotaCardDTO `json:"reporte_mascota"`
}

// EstadoGuardadoDTO informa si un reporte está guardado por el usuario autenticado y en qué colección.
type EstadoGuardadoDTO struct {
	Guardado    bool    `json:"guardado"`
	IDColeccion *string `json:"id_coleccion,omitempty"`
}
