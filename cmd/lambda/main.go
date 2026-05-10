package main

import (
	"context"
	"log"
	"mascotas/internal/application/usecase"
	router_http "mascotas/internal/infrastructure/http"
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/persistence"
	"mascotas/internal/infrastructure/service"
	"mascotas/internal/infrastructure/ws"
	"os"
	"strings"
	"sync"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	ginadapter "github.com/awslabs/aws-lambda-go-api-proxy/gin"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	ginLambda *ginadapter.GinLambda
	once      sync.Once
)

func initialize() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL variable not set")
	}

	// Optimizaciones para Supabase Pooler
	if !strings.Contains(dsn, "sslmode") {
		if strings.Contains(dsn, "?") {
			dsn += "&sslmode=disable"
		} else {
			dsn += "?sslmode=disable"
		}
	}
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

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:                              false,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Repositorios
	especieRepo := persistence.NewPostgresEspecieRepository(db)
	razaRepo := persistence.NewPostgresRazaRepository(db)
	reporteRepo := persistence.NewPostgresReporteMascotaRepository(db)
	historialRepo := persistence.NewPostgresHistorialRepository(db)
	roleRepo := persistence.NewPostgresRoleRepository(db)
	usuarioRepo := persistence.NewPostgresUsuarioRepository(db)
	notifRepo := persistence.NewPostgresNotificacionRepository(db)
	comentarioRepo := persistence.NewPostgresComentarioRepository(db)
	likeRepo := persistence.NewPostgresLikeRepository(db)
	likeComentarioRepo := persistence.NewPostgresLikeComentarioRepository(db)
	solicitudDesbaneoRepo := persistence.NewPostgresSolicitudDesbaneoRepository(db)
	amistadRepo := persistence.NewPostgresAmistadRepository(db)
	chatRepo := persistence.NewPostgresChatRepository(db)
	moderacionRepo := persistence.NewPostgresModeracionRepository(db)
	denunciaRepo := persistence.NewPostgresDenunciaRepository(db)

	// Servicios
	emailService := service.NewEmailService()
	notifHub := ws.GetNotificationHub()

	// Casos de Uso
	especieUC := usecase.NewEspecieUseCase(especieRepo)
	razaUC := usecase.NewRazaUseCase(razaRepo)
	roleUC := usecase.NewRoleUseCase(roleRepo)
	usuarioUC := usecase.NewUsuarioUseCase(usuarioRepo, roleRepo, emailService)
	authUC := usecase.NewAuthUseCase(usuarioRepo)
	notifUC := usecase.NewNotificacionUseCase(notifRepo, usuarioRepo, notifHub)
	comentarioUC := usecase.NewComentarioUseCase(comentarioRepo, notifUC, reporteRepo, usuarioRepo)
	reporteUC := usecase.NewReporteMascotaUseCase(reporteRepo, historialRepo, usuarioRepo, notifUC)
	likeUC := usecase.NewLikeUseCase(likeRepo, notifUC, reporteRepo)
	likeComentarioUC := usecase.NewLikeComentarioUseCase(likeComentarioRepo, notifUC, comentarioRepo)
	solicitudDesbaneoUC := usecase.NewSolicitudDesbaneoUseCase(solicitudDesbaneoRepo, usuarioRepo)
	amistadUC := usecase.NewAmistadUseCase(amistadRepo, usuarioRepo)
	chatUC := usecase.NewChatUseCase(chatRepo, usuarioRepo, notifUC)
	moderacionUC := usecase.NewModeracionUseCase(moderacionRepo, usuarioRepo, comentarioRepo, reporteRepo)
	denunciaUC := usecase.NewDenunciaUseCase(denunciaRepo, usuarioRepo, reporteRepo, comentarioRepo)

	// Handlers
	especieHandler := handlers.NewEspecieHandler(especieUC)
	razaHandler := handlers.NewRazaHandler(razaUC)
	roleHandler := handlers.NewRoleHandler(roleUC)
	usuarioHandler := handlers.NewUsuarioHandler(usuarioUC)
	authHandler := handlers.NewAuthHandler(authUC)
	notifHandler := handlers.NewNotificacionHandler(notifUC, notifHub)
	comentarioHandler := handlers.NewComentarioHandler(comentarioUC)
	reporteHandler := handlers.NewReporteMascotaHandler(reporteUC)
	likeHandler := handlers.NewLikeHandler(likeUC, likeRepo)
	likeComentarioHandler := handlers.NewLikeComentarioHandler(likeComentarioUC, likeComentarioRepo)
	solicitudDesbaneoHandler := handlers.NewSolicitudDesbaneoHandler(solicitudDesbaneoUC)
	amistadHandler := handlers.NewAmistadHandler(amistadUC)
	chatHandler := handlers.NewChatHandler(chatUC)
	moderacionHandler := handlers.NewModeracionHandler(moderacionUC)
	denunciaHandler := handlers.NewDenunciaHandler(denunciaUC)

	// Router
	gin.SetMode(gin.ReleaseMode)
	r := router_http.NewRouter(reporteHandler, usuarioHandler, authHandler, comentarioHandler, likeHandler, likeComentarioHandler, solicitudDesbaneoHandler, amistadHandler, chatHandler, moderacionHandler, denunciaHandler, notifHandler, roleHandler, especieHandler, razaHandler, usuarioRepo)

	ginLambda = ginadapter.New(r)
}

func Handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	once.Do(initialize)
	return ginLambda.ProxyWithContext(ctx, req)
}

func main() {
	lambda.Start(Handler)
}
