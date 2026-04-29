package entity

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// Restriccion representa una limitación temporal aplicada a un usuario para una acción específica.
type Restriccion struct {
	Tipo     string    `json:"tipo"` // comentario | publicacion | perfil | chat
	Hasta    time.Time `json:"hasta"`
	Razon    string    `json:"razon,omitempty"`
	CreadoEn time.Time `json:"creado_en"`
}

// RestriccionList es un slice de Restriccion que se serializa como jsonb en PostgreSQL
type RestriccionList []Restriccion

func (r RestriccionList) Value() (driver.Value, error) {
	if r == nil {
		return "[]", nil
	}
	b, err := json.Marshal(r)
	return string(b), err
}

func (r *RestriccionList) Scan(value interface{}) error {
	if value == nil {
		*r = RestriccionList{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return errors.New("tipo no soportado para RestriccionList")
	}
	return json.Unmarshal(bytes, r)
}

// IsRestricted verifica si un tipo de acción está restringido actualmente
func (r RestriccionList) IsRestricted(tipo string) bool {
	now := time.Now()
	for _, res := range r {
		if res.Tipo == tipo && res.Hasta.After(now) {
			return true
		}
	}
	return false
}
