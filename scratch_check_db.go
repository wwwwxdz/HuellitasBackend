package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// DSN de conexión remota al Supabase del usuario
	dsn := "postgresql://postgres:ziodtjuwpxeufguuz5787abqwa6krhvc@161.132.53.85:5434/postgres?sslmode=disable"

	fmt.Println("Conectando a la base de datos remota en 161.132.53.85:5434...")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Error al abrir la base de datos: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Error de ping a la base de datos: %v", err)
	}
	fmt.Println("¡Conexión exitosa!")

	// 1. Listar bases de datos
	fmt.Println("\n--- BASES DE DATOS DISPONIBLES ---")
	rows, err := db.Query("SELECT datname FROM pg_database WHERE datistemplate = false;")
	if err != nil {
		log.Fatalf("Error al obtener bases de datos: %v", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			fmt.Printf("- %s\n", name)
		}
	}
	rows.Close()

	// 2. Listar tablas en el esquema public
	fmt.Println("\n--- TABLAS EN ESQUEMA 'public' ---")
	rows, err = db.Query("SELECT table_name FROM information_schema.tables WHERE table_schema = 'public';")
	if err != nil {
		log.Fatalf("Error al obtener tablas: %v", err)
	}
	count := 0
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			fmt.Printf("- %s\n", name)
			count++
		}
	}
	rows.Close()
	fmt.Printf("Total de tablas en public: %d\n", count)
}
