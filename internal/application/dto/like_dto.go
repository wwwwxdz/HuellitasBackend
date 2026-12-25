package dto

import (
	"mascotas/internal/domain/entity"
	"time"
)

// LikeEstadoDTO unifica la respuesta de estado de likes para reportes y comentarios,
// manteniendo compatibilidad con ambos pares de claves esperados por los clientes.
type LikeEstadoDTO struct {
	Liked           bool  `json:"liked"`
	Total           int64 `json:"total"`
	LikedPorUsuario bool  `json:"liked_por_usuario"`
	TotalLikes      int64 `json:"total_likes"`
}

func NewLikeEstadoDTO(liked bool, total int64) LikeEstadoDTO {
	return LikeEstadoDTO{
		Liked:           liked,
		Total:           total,
		LikedPorUsuario: liked,
		TotalLikes:      total,
	}
}

// LikeReporteItemDTO representa un elemento del historial de likes de un usuario sin exponer entidades crudas.
type LikeReporteItemDTO struct {
	IDUsuario        string                        `json:"id_usuario"`
	IDReporteMascota string                        `json:"id_reporte_mascota"`
	CreadoEn         time.Time                     `json:"creado_en"`
	ReporteMascota   ReporteMascotaSimplificadoDTO `json:"reporte_mascota"`
}

func ToLikeReporteItemDTO(l entity.LikeReporte) LikeReporteItemDTO {
	return LikeReporteItemDTO{
		IDUsuario:        l.IDUsuario,
		IDReporteMascota: l.IDReporteMascota,
		CreadoEn:         l.CreadoEn,
		ReporteMascota:   ToReporteMascotaSimplificadoDTO(l.ReporteMascota),
	}
}

func ToLikeReporteItemDTOList(likes []entity.LikeReporte) []LikeReporteItemDTO {
	result := make([]LikeReporteItemDTO, len(likes))
	for i, l := range likes {
		result[i] = ToLikeReporteItemDTO(l)
	}
	return result
}

// LikeReporteFeedItemDTO versión ligera para la pestaña de Gustados en el perfil móvil (?view=feed).
type LikeReporteFeedItemDTO struct {
	IDUsuario        string                `json:"id_usuario"`
	IDReporteMascota string                `json:"id_reporte_mascota"`
	CreadoEn         time.Time             `json:"creado_en"`
	ReporteMascota   ReporteMascotaFeedDTO `json:"reporte_mascota"`
}

func ToLikeReporteFeedItemDTOList(likes []entity.LikeReporte) []LikeReporteFeedItemDTO {
	result := make([]LikeReporteFeedItemDTO, len(likes))
	for i, l := range likes {
		result[i] = LikeReporteFeedItemDTO{
			IDUsuario:        l.IDUsuario,
			IDReporteMascota: l.IDReporteMascota,
			CreadoEn:         l.CreadoEn,
			ReporteMascota:   ToReporteMascotaFeedDTO(l.ReporteMascota),
		}
	}
	return result
}

// CompartidoReporteFeedItemDTO versión ligera para la pestaña de Compartidos en el perfil (?view=feed).
type CompartidoReporteFeedItemDTO struct {
	IDCompartido     string                `json:"id_compartido"`
	IDUsuario        string                `json:"id_usuario"`
	IDReporteMascota string                `json:"id_reporte_mascota"`
	CreadoEn         time.Time             `json:"creado_en"`
	ReporteMascota   ReporteMascotaFeedDTO `json:"reporte_mascota"`
}

func ToCompartidoReporteFeedItemDTOList(compartidos []entity.Compartir) []CompartidoReporteFeedItemDTO {
	result := make([]CompartidoReporteFeedItemDTO, len(compartidos))
	for i, c := range compartidos {
		result[i] = CompartidoReporteFeedItemDTO{
			IDCompartido:     c.IDCompartido,
			IDUsuario:        c.IDUsuario,
			IDReporteMascota: c.IDReporteMascota,
			CreadoEn:         c.CreadoEn,
			ReporteMascota:   ToReporteMascotaFeedDTO(c.ReporteMascota),
		}
	}
	return result
}
