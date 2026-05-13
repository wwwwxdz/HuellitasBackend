package persistence

import "github.com/google/uuid"

// isUUID verifica si una cadena tiene un formato de UUID válido.
func isUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
