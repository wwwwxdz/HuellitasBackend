package main

import (
	"context"
	"fmt"
	"log"
	"mascotas/internal/domain/entity"
	"mascotas/internal/infrastructure/persistence"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL variable not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:                              false,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}

	fmt.Println("🚀 Conectado con éxito a la base de datos. Buscando un usuario para la prueba...")

	var usuario entity.Usuario
	if err := db.First(&usuario).Error; err != nil {
		log.Fatalf("Error al obtener primer usuario: %v", err)
	}

	fmt.Printf("👤 Usuario seleccionado para prueba: %s (%s) [ID: %s]\n", usuario.Nombre, usuario.Email, usuario.IDUsuario)

	// Guardar estado original
	originalEstaBaneado := usuario.EstaBaneado
	originalBaneadoHasta := usuario.BaneadoHasta

	fmt.Println("⏳ Aplicando baneo temporal expirado (hace 5 minutos)...")
	pastTime := time.Now().Add(-5 * time.Minute)
	err = db.Model(&entity.Usuario{}).Where("id_usuario = ?", usuario.IDUsuario).Updates(map[string]interface{}{
		"esta_baneado":  true,
		"baneado_hasta": &pastTime,
	}).Error
	if err != nil {
		log.Fatalf("Error al configurar baneo temporal en base de datos: %v", err)
	}

	// Instanciar el repositorio
	repo := persistence.NewPostgresUsuarioRepository(db)

	fmt.Println("🔍 Consultando al usuario a través del repositorio (GetByID)...")
	ctx := context.Background()
	userLoaded, err := repo.GetByID(ctx, usuario.IDUsuario)
	if err != nil {
		log.Fatalf("Error al llamar a GetByID: %v", err)
	}

	fmt.Printf("📊 Estado retornado por GetByID: EstaBaneado = %v, BaneadoHasta = %v\n", userLoaded.EstaBaneado, userLoaded.BaneadoHasta)

	// Consultar de nuevo directamente desde la base de datos para verificar persistencia
	var userDB entity.Usuario
	if err := db.First(&userDB, "id_usuario = ?", usuario.IDUsuario).Error; err != nil {
		log.Fatalf("Error al recargar usuario de la base de datos: %v", err)
	}

	fmt.Printf("📊 Estado real en base de datos: esta_baneado = %v, baneado_hasta = %v\n", userDB.EstaBaneado, userDB.BaneadoHasta)

	// Validar éxito
	if !userLoaded.EstaBaneado && userDB.EstaBaneado == false && userDB.BaneadoHasta == nil {
		fmt.Println("✅ PRUEBA EXITOSA: El baneo expirado se ha levantado automáticamente y se persistió en la BD.")
	} else {
		fmt.Println("❌ PRUEBA FALLIDA: El baneo no se levantó correctamente.")
	}

	// Restaurar estado original
	fmt.Println("🔄 Restaurando el estado original del usuario...")
	err = db.Model(&entity.Usuario{}).Where("id_usuario = ?", usuario.IDUsuario).Updates(map[string]interface{}{
		"esta_baneado":  originalEstaBaneado,
		"baneado_hasta": originalBaneadoHasta,
	}).Error
	if err != nil {
		log.Printf("Advertencia: No se pudo restaurar el estado original del usuario: %v", err)
	} else {
		fmt.Println("✨ Estado del usuario restaurado con éxito.")
	}
}
