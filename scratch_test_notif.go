package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/persistence"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Probar el regex con diferentes strings
	tests := []string{
		"@guille​ ", // con zero-width space
		"@guille",
		"@guille ",
		"hola @guille como estas",
		"mencionando a @guille y a @Furimiaw",
		"@guille\u200B",
		"@guille\u200B ",
		"@guille_123",
		"@guille.test",
	}

	fmt.Println("=== PRUEBAS DE REGEX ===")
	for _, t := range tests {
		nombres := usecase.ExtraerMenciones(t)
		fmt.Printf("Texto: %q -> Nombres: %v\n", t, nombres)
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error al cargar .env:", err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Error al conectar a DB:", err)
	}

	fmt.Println("\n=== PRUEBA DE BASE DE DATOS ===")
	usuarioRepo := persistence.NewPostgresUsuarioRepository(db)
	
	testNames := []string{"guille"}
	usuarios, err := usuarioRepo.GetByNames(context.Background(), testNames)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Buscando %v -> Encontrados: %d\n", testNames, len(usuarios))
	for _, u := range usuarios {
		fmt.Printf("  - ID: %s, Nombre: %s\n", u.IDUsuario, u.Nombre)
	}
}

