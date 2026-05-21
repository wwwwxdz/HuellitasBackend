package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Notificacion struct {
	IDNotificacion string `gorm:"column:id_notificacion;primaryKey"`
	IDUsuario      string `gorm:"column:id_usuario"`
	IDActor        string `gorm:"column:id_actor"`
	Tipo           string `gorm:"column:tipo"`
	Mensaje        string `gorm:"column:mensaje"`
	IDEntidad      string `gorm:"column:id_entidad"`
}

func (Notificacion) TableName() string {
	return "notificacions"
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// Buscar si existe alguna notificación de MENCION para guille
	var notifs []Notificacion
	db.Where("id_usuario = ? AND tipo = ?", "16f69210-fc96-43cb-9fec-af446c2a8af0", "MENCION").Find(&notifs)
	fmt.Printf("Notificaciones de MENCION encontradas para guille: %d\n", len(notifs))
	for _, n := range notifs {
		fmt.Printf("  - ID: %s, Mensaje: %q, Actor: %s, IDEntidad: %s\n", n.IDNotificacion, n.Mensaje, n.IDActor, n.IDEntidad)
	}
}
