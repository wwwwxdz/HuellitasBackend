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
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error .env: %v", err)
	}
	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error con: %v", err)
	}

	fmt.Println("Listando triggers en like_reportes:")
	type Trigger struct {
		TriggerName string `gorm:"column:trigger_name"`
		Event       string `gorm:"column:event_manipulation"`
		Timing      string `gorm:"column:action_timing"`
	}
	var triggers []Trigger
	err = db.Raw(`
		SELECT trigger_name, event_manipulation, action_timing 
		FROM information_schema.triggers 
		WHERE event_object_table = 'like_reportes'
	`).Scan(&triggers).Error
	if err != nil {
		log.Fatalf("Error al obtener triggers: %v", err)
	}

	for _, t := range triggers {
		fmt.Printf("Trigger: %s | Evento: %s | Timing: %s\n", t.TriggerName, t.Event, t.Timing)
	}

	if len(triggers) == 0 {
		fmt.Println("No hay triggers en like_reportes.")
	}
}
