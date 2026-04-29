package main

import (
	"log"

	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	router_http "mascotas/internal/infrastructure/http"
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/persistence"
	"mascotas/internal/infrastructure/service"
	"mascotas/internal/infrastructure/ws"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "mascotas/docs"
)

// @title           Huellitas API
// @version         1.0
// @description     API para la gestión de mascotas en el refugio Huellitas.
// @contact.name    Equipo Huellitas
// @contact.url     http://www.huellitas.com
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL variable not set")
	}

	// Supabase Pooler (Transaction mode) requires prepareThreshold=0.
	// We also add default_query_exec_mode=simple_protocol to fully disable prepared statements.
	if !strings.Contains(dsn, "prepareThreshold") {
		if strings.Contains(dsn, "?") {
			dsn += "&prepareThreshold=0"
		} else {
			dsn += "?prepareThreshold=0"
		}
	}
	if !strings.Contains(dsn, "default_query_exec_mode") {
		if strings.Contains(dsn, "?") {
			dsn += "&default_query_exec_mode=simple_protocol"
		} else {
			dsn += "?default_query_exec_mode=simple_protocol"
		}
	}

	// Conectar a la base de datos (Supabase)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:                              false,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Habilitar extensión pgvector
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		log.Printf("Warning: no se pudo habilitar la extensión vector: %v", err)
	}

	// Migración manual forzada para cambiar varchar(10) a text (GORM a veces falla en esto con Postgres)
	log.Println("Ejecutando migraciones manuales de tipos de datos...")
	manualMigrations := []string{
		"ALTER TABLE usuarios ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE roles ALTER COLUMN id_role TYPE text",
		"ALTER TABLE reporte_mascotas ALTER COLUMN id_reporte_mascota TYPE text",
		"ALTER TABLE reporte_mascotas ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE reporte_mascotas ALTER COLUMN id_chat TYPE text",
		"ALTER TABLE imagen_mascotas ALTER COLUMN id_imagen_mascota TYPE text",
		"ALTER TABLE imagen_mascotas ALTER COLUMN id_reporte_mascota TYPE text",
		"ALTER TABLE mensajes ALTER COLUMN id_mensaje TYPE text",
		"ALTER TABLE mensajes ALTER COLUMN id_chat TYPE text",
		"ALTER TABLE mensajes ALTER COLUMN id_remitente TYPE text",
		"ALTER TABLE chats ALTER COLUMN id_chat TYPE text",
		"ALTER TABLE chats ALTER COLUMN id_usuario_uno TYPE text",
		"ALTER TABLE chats ALTER COLUMN id_usuario_dos TYPE text",
		"ALTER TABLE historial_reporte_mascotas ALTER COLUMN id_historial_reporte TYPE text",
		"ALTER TABLE historial_reporte_mascotas ALTER COLUMN id_reporte_mascota TYPE text",
		"ALTER TABLE historial_reporte_mascotas ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE notificaciones ALTER COLUMN id_notificacion TYPE text",
		"ALTER TABLE notificaciones ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE notificaciones ALTER COLUMN id_actor TYPE text",
		"ALTER TABLE notificaciones ALTER COLUMN id_entidad TYPE text",
		"ALTER TABLE like_reportes ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE like_reportes ALTER COLUMN id_reporte_mascota TYPE text",
		"ALTER TABLE like_comentarios ALTER COLUMN id_usuario TYPE text",
		"ALTER TABLE like_comentarios ALTER COLUMN id_comentario TYPE text",
	}

	for _, sql := range manualMigrations {
		if err := db.Exec(sql).Error; err != nil {
			log.Printf("Aviso en migración manual (%s): %v", sql, err)
		}
	}

	// Migrar el esquema en orden de dependencias (primero tablas sin FK.)
	if err := db.AutoMigrate(
		// Nivel 0 - Sin dependencias
		&entity.Role{},
		&entity.Usuario{},
		// Nivel 1 - Dependen solo de Usuario
		&entity.Chat{},
		&entity.LimiteComparacionUsuario{},
		&entity.Notificacion{},
		&entity.RegistroModeracion{},
		&entity.SolicitudDesbaneo{},
		&entity.UsuarioBloqueado{},
		&entity.Denuncia{},
		// Nivel 2 - Dependen de Usuario y/o Chat
		&entity.ReporteMascota{},
		&entity.IntentoComparacion{},
		&entity.Mensaje{},
		// Nivel 3 - Dependen de ReporteMascota
		&entity.ImagenMascota{},
		&entity.HistorialReporteMascota{},
		&entity.ComentarioReporte{},
		&entity.LikeReporte{},
		&entity.LikeComentario{},
		&entity.RegistroUso{},
		// Nivel 4 - Dependen de IntentoComparacion y/o ReporteMascota
		&entity.CoincidenciaComparacion{},
		// Nivel 5 - Dependen de ComentarioReporte
		&entity.ImagenComentario{},
	); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Inicializar dependencias (Inyección de dependencias)
	reporteRepo    := persistence.NewPostgresReporteMascotaRepository(db)
	historialRepo  := persistence.NewPostgresHistorialRepository(db)
	reporteUC      := usecase.NewReporteMascotaUseCase(reporteRepo, historialRepo)
	reporteHandler := handlers.NewReporteMascotaHandler(reporteUC)

	roleRepo       := persistence.NewPostgresRoleRepository(db)
	roleUC         := usecase.NewRoleUseCase(roleRepo)
	roleHandler    := handlers.NewRoleHandler(roleUC)

	usuarioRepo    := persistence.NewPostgresUsuarioRepository(db)
	emailService   := service.NewEmailService()
	usuarioUC      := usecase.NewUsuarioUseCase(usuarioRepo, roleRepo, emailService)
	usuarioHandler := handlers.NewUsuarioHandler(usuarioUC)

	authUC      := usecase.NewAuthUseCase(usuarioRepo)
	authHandler := handlers.NewAuthHandler(authUC)



	// Notificaciones (singleton hub)
	notifHub := ws.GetNotificationHub()
	notifRepo := persistence.NewPostgresNotificacionRepository(db)
	notifUC := usecase.NewNotificacionUseCase(notifRepo, notifHub)
	notifHandler := handlers.NewNotificacionHandler(notifUC, notifHub)

	comentarioRepo := persistence.NewPostgresComentarioRepository(db)
	comentarioUC := usecase.NewComentarioUseCase(comentarioRepo, notifUC, reporteRepo)
	comentarioHandler := handlers.NewComentarioHandler(comentarioUC)

	likeRepo := persistence.NewPostgresLikeRepository(db)
	likeUC := usecase.NewLikeUseCase(likeRepo, notifUC, reporteRepo)
	likeHandler := handlers.NewLikeHandler(likeUC, likeRepo)

	likeComentarioRepo := persistence.NewPostgresLikeComentarioRepository(db)
	likeComentarioUC := usecase.NewLikeComentarioUseCase(likeComentarioRepo, notifUC, comentarioRepo)
	likeComentarioHandler := handlers.NewLikeComentarioHandler(likeComentarioUC, likeComentarioRepo)

	solicitudDesbaneoRepo    := persistence.NewPostgresSolicitudDesbaneoRepository(db)
	solicitudDesbaneoUC      := usecase.NewSolicitudDesbaneoUseCase(solicitudDesbaneoRepo, usuarioRepo)
	solicitudDesbaneoHandler := handlers.NewSolicitudDesbaneoHandler(solicitudDesbaneoUC)

	amistadRepo    := persistence.NewPostgresAmistadRepository(db)
	amistadUC      := usecase.NewAmistadUseCase(amistadRepo, usuarioRepo)
	amistadHandler := handlers.NewAmistadHandler(amistadUC)

	chatRepo    := persistence.NewPostgresChatRepository(db)
	chatUC      := usecase.NewChatUseCase(chatRepo, usuarioRepo)
	chatHandler := handlers.NewChatHandler(chatUC)

	moderacionRepo    := persistence.NewPostgresModeracionRepository(db)
	moderacionUC      := usecase.NewModeracionUseCase(moderacionRepo, usuarioRepo, comentarioRepo, reporteRepo)
	moderacionHandler := handlers.NewModeracionHandler(moderacionUC)

	denunciaRepo    := persistence.NewPostgresDenunciaRepository(db)
	denunciaUC      := usecase.NewDenunciaUseCase(denunciaRepo, usuarioRepo, reporteRepo, comentarioRepo)
	denunciaHandler := handlers.NewDenunciaHandler(denunciaUC)

	// Iniciar servidor HTTP
	r := router_http.NewRouter(reporteHandler, usuarioHandler, authHandler, comentarioHandler, likeHandler, likeComentarioHandler, solicitudDesbaneoHandler, amistadHandler, chatHandler, moderacionHandler, denunciaHandler, notifHandler, roleHandler, usuarioRepo)

	// Seed roles si no existen
	seedRoles(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}

func seedRoles(db *gorm.DB) {
	roles := []entity.Role{
		{
			IDRole: "admin", 
			Nombre: "Administrador", 
			Slug: "admin", 
			Color: "#ef4444", 
			Descripcion: "Acceso total al sistema",
			Permisos: entity.PermisoList{
				{Vista: "dashboard", Acciones: []string{"leer"}},
				{Vista: "usuarios", Acciones: []string{"leer", "crear", "editar", "eliminar"}},
				{Vista: "permisos", Acciones: []string{"leer", "crear", "editar", "eliminar"}},
			},
		},
		{
			IDRole: "mod", 
			Nombre: "Moderador", 
			Slug: "moderator", 
			Color: "#a855f7", 
			Descripcion: "Gestión de reportes y usuarios",
			Permisos: entity.PermisoList{
				{Vista: "reportes", Acciones: []string{"leer", "crear", "editar", "eliminar"}},
				{Vista: "comentarios", Acciones: []string{"leer", "crear", "eliminar"}},
				{Vista: "mod_contenido", Acciones: []string{"leer", "editar", "eliminar"}},
			},
		},
		{
			IDRole: "user", 
			Nombre: "Usuario", 
			Slug: "user", 
			Color: "#6366f1", 
			Descripcion: "Usuario estándar",
			Permisos: entity.PermisoList{
				{Vista: "reportes", Acciones: []string{"leer", "crear"}},
				{Vista: "comentarios", Acciones: []string{"leer", "crear"}},
				{Vista: "chats", Acciones: []string{"leer"}},
			},
		},
	}

	for _, r := range roles {
		var existing entity.Role
		result := db.Where("slug = ?", r.Slug).First(&existing)
		if result.Error != nil {
			// No existe, crear
			db.Create(&r)
		} else {
			// Existe, actualizar nombre y color por si cambiaron en el seed
			db.Model(&existing).Updates(map[string]interface{}{
				"nombre":   r.Nombre,
				"color":    r.Color,
				"permisos": r.Permisos,
			})
		}
	}
}
