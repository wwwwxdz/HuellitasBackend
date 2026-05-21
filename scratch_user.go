package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Usuario struct {
	IDUsuario  string `gorm:"column:id_usuario;primaryKey"`
	Nombre     string `gorm:"column:nombre"`
	Email      string `gorm:"column:email"`
	FotoPerfil string `gorm:"column:foto_perfil"`
	Ubicacion  string `gorm:"column:ubicacion"` // geometry string
	Radio      float64 `gorm:"column:radio"`
}

func (Usuario) TableName() string {
	return "usuarios"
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

	// 1. Buscar a guille por ID
	var u Usuario
	err = db.Where("id_usuario = ?", "16f69210-fc96-43cb-9fec-af446c2a8af0").First(&u).Error
	if err != nil {
		fmt.Printf("Error al buscar usuario guille por ID: %v\n", err)
	} else {
		fmt.Printf("Usuario guille encontrado:\n  - ID: %q\n  - Nombre: %q\n  - Email: %q\n  - Foto: %q\n  - Radio: %f\n", 
			u.IDUsuario, u.Nombre, u.Email, u.FotoPerfil, u.Radio)
	}

	// 2. Buscar por nombre "guille"
	var u2 Usuario
	err = db.Where("LOWER(nombre) = LOWER(?)", "guille").First(&u2).Error
	if err != nil {
		fmt.Printf("Error al buscar usuario por nombre 'guille': %v\n", err)
	} else {
		fmt.Printf("Usuario por nombre 'guille' encontrado:\n  - ID: %q\n  - Nombre: %q\n", u2.IDUsuario, u2.Nombre)
	}

	// 3. Ver todas las notificaciones para guille
	type Notificacion struct {
		IDNotificacion string `gorm:"column:id_notificacion"`
		Tipo           string `gorm:"column:tipo"`
		Mensaje        string `gorm:"column:mensaje"`
		Leido          bool   `gorm:"column:leido"`
		CreadoEn       string `gorm:"column:creado_en"`
	}
	var notifs []Notificacion
	db.Table("notificacions").Where("id_usuario = ?", "16f69210-fc96-43cb-9fec-af446c2a8af0").Order("creado_en desc").Limit(5).Find(&notifs)
	fmt.Printf("Últimas 5 notificaciones de guille:\n")
	for _, n := range notifs {
		fmt.Printf("  - ID: %s, Tipo: %s, Mensaje: %q, Leido: %t, Creado: %s\n", n.IDNotificacion, n.Tipo, n.Mensaje, n.Leido, n.CreadoEn)
	}
}
