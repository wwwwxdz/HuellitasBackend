package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// PreferenciasNotificacion controla qué tipos de notificaciones desea recibir el usuario
// y qué reportes filtrados desea recibir dentro de su mapa de cobertura.
type PreferenciasNotificacion struct {
	AlertasCercanas bool     `json:"alertas_cercanas"` // REPORTE_CERCANO y AVISTAMIENTO_CERCANO
	Avistamientos   bool     `json:"avistamientos"`    // AVISTAMIENTO en mis reportes
	Mensajes        bool     `json:"mensajes"`         // MENSAJE de chat
	Menciones       bool     `json:"menciones"`        // MENCION con @
	Comentarios     bool     `json:"comentarios"`      // COMENTARIO y RESPUESTA
	Likes           bool     `json:"likes"`            // LIKE y COMPARTIDO
	EstadosReporte  []int    `json:"estados_reporte"`  // Vacío = todos los estados activos (1=encontrado, 2=perdido, 3=avistado, 5=adopcion)
	EspeciesIDs     []string `json:"especies_ids"`     // Vacío = todas las especies
}

// DefaultPreferenciasNotificacion devuelve la configuración por defecto (todo activo, sin filtros restrictivos).
func DefaultPreferenciasNotificacion() PreferenciasNotificacion {
	return PreferenciasNotificacion{
		AlertasCercanas: true,
		Avistamientos:   true,
		Mensajes:        true,
		Menciones:       true,
		Comentarios:     true,
		Likes:           true,
		EstadosReporte:  []int{},
		EspeciesIDs:     []string{},
	}
}

// Normalize garantiza slices no nulos, sin duplicados y con valores válidos.
func (p *PreferenciasNotificacion) Normalize() {
	validEstados := make([]int, 0, len(p.EstadosReporte))
	seenEstado := make(map[int]struct{}, len(p.EstadosReporte))
	for _, e := range p.EstadosReporte {
		if e < 1 || e > 5 {
			continue
		}
		if _, dup := seenEstado[e]; dup {
			continue
		}
		seenEstado[e] = struct{}{}
		validEstados = append(validEstados, e)
	}
	p.EstadosReporte = validEstados

	validEspecies := make([]string, 0, len(p.EspeciesIDs))
	seenEspecie := make(map[string]struct{}, len(p.EspeciesIDs))
	for _, raw := range p.EspeciesIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, err := uuid.Parse(trimmed); err != nil {
			continue
		}
		if _, dup := seenEspecie[trimmed]; dup {
			continue
		}
		seenEspecie[trimmed] = struct{}{}
		validEspecies = append(validEspecies, trimmed)
	}
	p.EspeciesIDs = validEspecies
}

// PermiteTipo indica si el usuario tiene habilitado recibir notificaciones de un tipo concreto.
// Las alertas de sistema críticas (MODERACION, MATCH_IA) siempre se entregan.
func (p PreferenciasNotificacion) PermiteTipo(tipo string) bool {
	switch strings.ToUpper(strings.TrimSpace(tipo)) {
	case NotifTipoReporteCercano, NotifTipoAvistamientoCercano:
		return p.AlertasCercanas
	case NotifTipoAvistamiento:
		return p.Avistamientos
	case NotifTipoMensaje:
		return p.Mensajes
	case NotifTipoMencion:
		return p.Menciones
	case NotifTipoComentario, NotifTipoRespuesta:
		return p.Comentarios
	case NotifTipoLike, NotifTipoCompartido:
		return p.Likes
	default:
		// MODERACION, MATCH_IA y cualquier alerta crítica del sistema siempre pasan
		return true
	}
}

func (p PreferenciasNotificacion) Value() (driver.Value, error) {
	copyPrefs := p
	copyPrefs.Normalize()
	b, err := json.Marshal(copyPrefs)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan deserializa JSONB aplicando defaults true para cualquier campo ausente (retrocompatible con '{}').
func (p *PreferenciasNotificacion) Scan(value interface{}) error {
	defaults := DefaultPreferenciasNotificacion()
	if value == nil {
		*p = defaults
		return nil
	}

	var raw []byte
	switch v := value.(type) {
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("tipo no soportado para PreferenciasNotificacion: %T", value)
	}

	if len(strings.TrimSpace(string(raw))) == 0 || strings.TrimSpace(string(raw)) == "{}" {
		*p = defaults
		return nil
	}

	var partial struct {
		AlertasCercanas *bool     `json:"alertas_cercanas"`
		Avistamientos   *bool     `json:"avistamientos"`
		Mensajes        *bool     `json:"mensajes"`
		Menciones       *bool     `json:"menciones"`
		Comentarios     *bool     `json:"comentarios"`
		Likes           *bool     `json:"likes"`
		EstadosReporte  *[]int    `json:"estados_reporte"`
		EspeciesIDs     *[]string `json:"especies_ids"`
	}

	if err := json.Unmarshal(raw, &partial); err != nil {
		*p = defaults
		return nil
	}

	res := defaults
	if partial.AlertasCercanas != nil {
		res.AlertasCercanas = *partial.AlertasCercanas
	}
	if partial.Avistamientos != nil {
		res.Avistamientos = *partial.Avistamientos
	}
	if partial.Mensajes != nil {
		res.Mensajes = *partial.Mensajes
	}
	if partial.Menciones != nil {
		res.Menciones = *partial.Menciones
	}
	if partial.Comentarios != nil {
		res.Comentarios = *partial.Comentarios
	}
	if partial.Likes != nil {
		res.Likes = *partial.Likes
	}
	if partial.EstadosReporte != nil {
		res.EstadosReporte = *partial.EstadosReporte
	}
	if partial.EspeciesIDs != nil {
		res.EspeciesIDs = *partial.EspeciesIDs
	}

	res.Normalize()
	*p = res
	return nil
}
