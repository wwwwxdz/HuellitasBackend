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

	// Configuración de CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(config))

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
			usuarios.GET("/:id", uh.GetByID)
			usuarios.PUT("/:id", uh.Update)
		}
	}

	return r
}
