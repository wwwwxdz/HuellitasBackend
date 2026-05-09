package usecase

import (
	"regexp"
)

// Soportamos letras, números, guiones, puntos, espacios y tildes. 
// La mención termina opcionalmente con \u200B (marcador de selección del frontend).
var mentionRegex = regexp.MustCompile(`@([a-zA-Z0-9áéíóúÁÉÍÓÚñÑ_.\s]+?)(?:[\x{200B}]|$)`)

// ExtraerMenciones devuelve una lista de nombres de usuario (sin el @) encontrados en el texto.
func ExtraerMenciones(texto string) []string {
	matches := mentionRegex.FindAllStringSubmatch(texto, -1)
	nombres := make([]string, 0)
	vistos := make(map[string]bool)

	for _, match := range matches {
		if len(match) > 1 {
			nombre := match[1]
			if !vistos[nombre] {
				nombres = append(nombres, nombre)
				vistos[nombre] = true
			}
		}
	}
	return nombres
}
