package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		log.Fatal("Error conectando a la BD:", err)
	}

	migrations := []string{
		`ALTER TABLE usuarios ALTER COLUMN permisos DROP DEFAULT`,
		`ALTER TABLE usuarios ALTER COLUMN permisos TYPE jsonb USING '[]'::jsonb`,
		`ALTER TABLE usuarios ALTER COLUMN permisos SET DEFAULT '[]'::jsonb`,
		`ALTER TABLE solicitud_desbaneos ADD COLUMN IF NOT EXISTS imagenes text[] DEFAULT '{}'`,
		`ALTER TABLE solicitud_desbaneos DROP COLUMN IF EXISTS id_usuario_moderador`,
		`ALTER TABLE solicitud_desbaneos ADD COLUMN IF NOT EXISTS id_usuario_moderador varchar(10)`,
	}

	for _, sql := range migrations {
		if err := db.Exec(sql).Error; err != nil {
			log.Fatalf("Error en migración '%s': %v", sql, err)
		}
		fmt.Println("✅", sql)
	}

	fmt.Println("\n✅ Migración completada: permisos ahora es jsonb")
}
