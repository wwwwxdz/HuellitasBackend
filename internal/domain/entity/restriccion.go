package entity

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// Restriccion representa una limitación temporal aplicada a un usuario para una acción específica.
type Restriccion struct {
	Tipo       string    `json:"tipo"` // comentario | publicacion | perfil | chat
	Hasta      time.Time `json:"hasta"`
	Razon      string    `json:"razon,omitempty"`
	CreadoEn   time.Time `json:"creado_en"`
	BaneadoPor string    `json:"baneado_por,omitempty"`
}

// RestriccionDetalle define la estructura detallada de un baneo temporal en el mapa.
type RestriccionDetalle struct {
	Activo       bool      `json:"activo"`
	Motivo       string    `json:"motivo"`
	BaneadoEn    time.Time `json:"baneado_en"`
	BaneadoHasta time.Time `json:"baneado_hasta"`
	BaneadoPor   string    `json:"baneado_por,omitempty"`
}

// RestriccionesMap mapea acciones restringidas (comentarios, publicaciones, etc) a sus detalles
type RestriccionesMap map[string]RestriccionDetalle

func (r RestriccionesMap) Value() (driver.Value, error) {
	if r == nil {
		return "{}", nil
	}
	b, err := json.Marshal(r)
	return string(b), err
}

func (r *RestriccionesMap) Scan(value interface{}) error {
	if value == nil {
		*r = RestriccionesMap{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return errors.New("tipo no soportado para RestriccionesMap")
	}

	// Limpiar espacios en blanco iniciales
	trimmed := trimmedLeftSpace(bytes)

	// Si empieza con '[', es el formato antiguo de array
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var antiguaList []Restriccion
		if err := json.Unmarshal(bytes, &antiguaList); err != nil {
			return err
		}
		*r = make(RestriccionesMap)
		for _, ant := range antiguaList {
			// Adaptar al nuevo formato
			(*r)[ant.Tipo] = RestriccionDetalle{
				Activo:       ant.Hasta.UTC().After(time.Now().UTC()),
				Motivo:       ant.Razon,
				BaneadoEn:    ant.CreadoEn,
				BaneadoHasta: ant.Hasta,
				BaneadoPor:   ant.BaneadoPor,
			}
		}
		return nil
	}

	// De lo contrario, se parsea como el nuevo mapa/objeto
	*r = make(RestriccionesMap)
	return json.Unmarshal(bytes, r)
}

func trimmedLeftSpace(b []byte) []byte {
	for i, c := range b {
		if c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			return b[i:]
		}
	}
	return b
}

// IsRestricted verifica si un tipo de acción está restringido actualmente
func (r RestriccionesMap) IsRestricted(tipo string) bool {
	_, restricted := r.GetActiveRestriccion(tipo)
	return restricted
}

// GetActiveRestriccion devuelve los detalles de la restricción activa si existe
func (r RestriccionesMap) GetActiveRestriccion(tipo string) (*RestriccionDetalle, bool) {
	if r == nil {
		return nil, false
	}
	det, ok := r[tipo]
	if !ok {
		return nil, false
	}
	if det.Activo && det.BaneadoHasta.UTC().After(time.Now().UTC()) {
		return &det, true
	}
	return nil, false
}
