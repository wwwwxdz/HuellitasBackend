package persistence

import "github.com/google/uuid"

// isUUID verifica si una cadena tiene un formato de UUID válido.
func isUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// validUUIDOrNil devuelve nil si la cadena es vacía o si no posee un formato de UUID válido.
func validUUIDOrNil(s string) interface{} {
	if s == "" || !isUUID(s) {
		return nil
	}
	return s
}

func nilIfZero(f float64) interface{} {
	if f == 0 {
		return nil
	}
	return f
}

func nilIfZeroInt(i int) interface{} {
	if i == 0 {
		return nil
	}
	return i
}

// orderByOrDefault devuelve 'asc' o 'desc', con 'desc' como valor por defecto.
func orderByOrDefault(s string) string {
	if s == "asc" {
		return "asc"
	}
	return "desc"
}
