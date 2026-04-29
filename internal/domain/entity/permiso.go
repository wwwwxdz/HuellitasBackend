package entity

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// Permiso representa el acceso a una vista con sus acciones permitidas
type Permiso struct {
	Vista    string   `json:"vista"`
	Acciones []string `json:"acciones"` // leer | editar | eliminar | crear
}

// PermisoList es un slice de Permiso que se serializa como jsonb en PostgreSQL
type PermisoList []Permiso

func (p PermisoList) Value() (driver.Value, error) {
	if p == nil {
		return "[]", nil
	}
	b, err := json.Marshal(p)
	return string(b), err
}

func (p *PermisoList) Scan(value interface{}) error {
	if value == nil {
		*p = PermisoList{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return errors.New("tipo no soportado para PermisoList")
	}
	return json.Unmarshal(bytes, p)
}

func (p PermisoList) HasPermission(vista, accion string) bool {
	for _, perm := range p {
		if perm.Vista == vista {
			for _, a := range perm.Acciones {
				if a == accion {
					return true
				}
			}
		}
	}
	return false
}

