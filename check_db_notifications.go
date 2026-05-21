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

	// Buscar las últimas 10 notificaciones
	var notifs []Notificacion
	db.Order("creado_en DESC").Limit(10).Find(&notifs)
	fmt.Printf("Últimas 10 notificaciones en el sistema:\n")
	for _, n := range notifs {
		fmt.Printf("  - ID: %s, Tipo: %q, Mensaje: %q, Actor: %s, UsuarioDestino: %s, IDEntidad: %s\n", n.IDNotificacion, n.Tipo, n.Mensaje, n.IDActor, n.IDUsuario, n.IDEntidad)
	}
}
