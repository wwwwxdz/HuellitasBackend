package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/persistence"
	"mascotas/internal/infrastructure/ws"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error al cargar .env:", err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Error al conectar a DB:", err)
	}

	fmt.Println("Conectado con éxito a Supabase")

	// Repositorios reales
	usuarioRepo := persistence.NewPostgresUsuarioRepository(db)
	notifRepo := persistence.NewPostgresNotificacionRepository(db)

	// Hub de WS (singleton)
	hub := ws.GetNotificationHub()

	// UseCase
	notifUC := usecase.NewNotificacionUseCase(notifRepo, usuarioRepo, nil, hub)

	// Definimos el comentario y actor
	idActor := "b52735f7-6b9e-4c2e-9cf7-d4ca08eb5fb8" // Furimiaw
	contenido := "@guille​ " // Con zero-width space
	idReporte := "7ccccd3b-63d4-4b29-b044-3ea24551f234"

	// Probamos la extracción
	nombres := usecase.ExtraerMenciones(contenido)
	fmt.Printf("Nombres extraídos: %v (longitud: %d)\n", nombres, len(nombres))

	if len(nombres) > 0 {
		ctx := context.Background()
		usuarios, err := usuarioRepo.GetByNames(ctx, nombres)
		if err != nil {
			fmt.Printf("Error al buscar usuarios por nombres: %v\n", err)
			return
		}

		fmt.Printf("Usuarios encontrados en DB: %d\n", len(usuarios))
		for _, u := range usuarios {
			fmt.Printf("  - ID: %s, Nombre: %s\n", u.IDUsuario, u.Nombre)

			if u.IDUsuario == idActor {
				fmt.Println("  [Saltando] Es el mismo actor")
				continue
			}

			fmt.Printf("Creando notificación para %s...\n", u.Nombre)
			err := notifUC.CrearNotificacion(ctx, usecase.CrearNotificacionInput{
				IDUsuario:   u.IDUsuario,
				IDActor:     idActor,
				Tipo:        "MENCION",
				Mensaje:     "te mencionó en un comentario",
				EntidadTipo: "REPORTE",
				IDEntidad:   idReporte,
			})
			if err != nil {
				fmt.Printf("❌ Error al crear notificación: %v\n", err)
			} else {
				fmt.Println("✅ Notificación creada con éxito en la DB")
			}
		}
	}
}
