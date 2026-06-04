package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Color struct {
	IDColor string `gorm:"column:id_color;type:uuid;primaryKey;default:gen_random_uuid()"`
	Nombre  string `gorm:"column:nombre;type:varchar(50);unique;not null"`
	Hex     string `gorm:"column:hex;type:varchar(7);not null"`
}

func (Color) TableName() string {
	return "colores"
}

func main() {
	// Cargar .env de la carpeta padre
	if err := godotenv.Load("../.env"); err != nil {
		if err = godotenv.Load(); err != nil {
			log.Println("Aviso: No se pudo cargar archivo .env, usando variables del sistema")
		}
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL no configurado")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal("Error de conexión:", err)
	}

	// 1. Crear tabla colores
	log.Println("Creando tabla colores...")
	err = db.Exec(`
		CREATE TABLE IF NOT EXISTS colores (
			id_color UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			nombre VARCHAR(50) UNIQUE NOT NULL,
			hex VARCHAR(7) NOT NULL,
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			actualizado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`).Error
	if err != nil {
		log.Fatal("Error al crear tabla colores:", err)
	}

	// 2. Poblar colores por defecto
	coloresIniciales := []Color{
		{Nombre: "Negro", Hex: "#1A1A1A"},
		{Nombre: "Blanco", Hex: "#FFFFFF"},
		{Nombre: "Gris", Hex: "#808080"},
		{Nombre: "Marrón", Hex: "#5A3825"},
		{Nombre: "Dorado", Hex: "#D4AF37"},
		{Nombre: "Naranja", Hex: "#FF7F50"},
		{Nombre: "Crema", Hex: "#FFFDD0"},
		{Nombre: "Atigrado", Hex: "#8B7355"},
		{Nombre: "Manchado", Hex: "#A0522D"},
		{Nombre: "Tricolor", Hex: "#8C6239"},
	}

	log.Println("Sembrando colores por defecto...")
	for _, c := range coloresIniciales {
		var count int64
		db.Model(&Color{}).Where("nombre = ?", c.Nombre).Count(&count)
		if count == 0 {
			if err := db.Create(&c).Error; err != nil {
				log.Printf("Error al crear color %s: %v", c.Nombre, err)
			} else {
				log.Printf("Color %s creado con éxito", c.Nombre)
			}
		} else {
			log.Printf("Color %s ya existe en la base de datos", c.Nombre)
		}
	}

	log.Println("Proceso de base de datos finalizado con éxito.")
}
