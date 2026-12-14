package dto

import "time"

// DenunciaDTO es la respuesta pública de una denuncia.
type DenunciaDTO struct {
	IDDenuncia    string            `json:"id_denuncia"`
	IDDenunciante string            `json:"id_denunciante"`
	Denunciante   UsuarioPublicoDTO `json:"denunciante"`
	TipoObjetivo  string            `json:"tipo_objetivo"`
	IDObjetivo    string            `json:"id_objetivo"`
	Motivo        string            `json:"motivo"`
	Descripcion   string            `json:"descripcion"`
	Estado        string            `json:"estado"`
	ObjetivoNombre string           `json:"objetivo_nombre,omitempty"`
	ObjetivoImagen string           `json:"objetivo_imagen,omitempty"`
	ObjetivoUsuarioID     string    `json:"objetivo_usuario_id,omitempty"`
	ObjetivoUsuarioNombre string    `json:"objetivo_usuario_nombre,omitempty"`
	CreadoEn      time.Time         `json:"creado_en"`
	RevisadoEn    *time.Time        `json:"revisado_en,omitempty"`
}

// DenunciaListResponse es la respuesta paginada de denuncias.
type DenunciaListResponse struct {
	Data  []DenunciaDTO `json:"data"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}
