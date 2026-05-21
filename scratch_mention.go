package main

import (
	"fmt"
	"regexp"
)

var mentionRegex = regexp.MustCompile(`@(?:([a-zA-Z0-9áéíóúÁÉÍÓÚñÑ_.\s]+?)\x{200B}|([a-zA-Z0-9áéíóúÁÉÍÓÚñÑ_.]+)(?:\s|$))`)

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

		if nombre != "" && !vistos[nombre] {
			nombres = append(nombres, nombre)
			vistos[nombre] = true
		}
	}
	return nombres
}

func main() {
	// Probar con zero-width space y espacios
	t1 := "@guille\u200b "
	t2 := "@guille "
	t3 := "@guille​ " // este tiene el zero-width space invisible de la queja
	
	fmt.Printf("t1 menciones: %v\n", ExtraerMenciones(t1))
	fmt.Printf("t2 menciones: %v\n", ExtraerMenciones(t2))
	fmt.Printf("t3 menciones: %v\n", ExtraerMenciones(t3))
}
