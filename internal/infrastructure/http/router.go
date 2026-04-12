package http

import (
	"mascotas/internal/infrastructure/http/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(h *handlers.ReporteMascotaHandler, uh *handlers.UsuarioHandler) *gin.Engine {
	r := gin.Default()

	// Configuración de CORS más robusta
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4200",
			"http://127.0.0.1:4200",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))


	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		reportes := api.Group("/reportes")
		{
			reportes.POST("/", h.Create)
			reportes.GET("/", h.GetAll)
			reportes.GET("/:id", h.GetByID)
			reportes.PUT("/:id", h.Update)
			reportes.DELETE("/:id", h.Delete)
		}

		usuarios := api.Group("/usuarios")
		{
			usuarios.POST("/", uh.Register)
			usuarios.GET("/", uh.GetAll)
			usuarios.GET("/stats", uh.GetStats)
			usuarios.GET("/:id", uh.GetByID)
			usuarios.PUT("/:id", uh.Update)
		}
	}

	return r
}
