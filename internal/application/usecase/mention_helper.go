package usecase

import (
	"regexp"
	"strings"
)

// Soportamos letras, números, guiones, puntos, espacios y tildes. 
// La mención termina opcionalmente con \u200B (marcador de selección del frontend).
// Soportamos dos tipos de menciones:
// 1. @Nombre con Espacios\u200B (con delimitador invisible del frontend)
// 2. @NombreSimple (hasta un espacio o fin de línea)
var mentionRegex = regexp.MustCompile(`@(?:([a-zA-Z0-9áéíóúÁÉÍÓÚñÑ_.\s]+?)\x{200B}|([a-zA-Z0-9áéíóúÁÉÍÓÚñÑ_.]+)(?:\s|$))`)

// ExtraerMenciones devuelve una lista de nombres de usuario (sin el @) encontrados en el texto.
func ExtraerMenciones(texto string) []string {
	matches := mentionRegex.FindAllStringSubmatch(texto, -1)
	nombres := make([]string, 0)
	vistos := make(map[string]bool)

	for _, match := range matches {
		nombre := ""
		if match[1] != "" {
			nombre = match[1] // Mención con delimitador
		} else if match[2] != "" {
			nombre = match[2] // Mención simple
		}

		nombre = strings.TrimSpace(nombre)
		if nombre != "" && !vistos[nombre] {
			nombres = append(nombres, nombre)
			vistos[nombre] = true
		}
	}
	return nombres
}

