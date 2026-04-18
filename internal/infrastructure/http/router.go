package http

import (
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/http/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(h *handlers.ReporteMascotaHandler, uh *handlers.UsuarioHandler, ah *handlers.AuthHandler, ch *handlers.ComentarioHandler, lh *handlers.LikeHandler, lch *handlers.LikeComentarioHandler, sdh *handlers.SolicitudDesbaNeoHandler) *gin.Engine {
	r := gin.Default()
	r.RedirectTrailingSlash = false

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

	// Auth
	r.POST("/auth/login", ah.Login)
	r.GET("/auth/me", middleware.JWTAuth(), ah.Me)

	api := r.Group("/api/v1")
	{
		reportes := api.Group("/reportes")
		{
			reportes.POST("", middleware.JWTAuth(), middleware.RequierePermiso("reportes", "crear"), h.Create)
			reportes.GET("", h.GetAll)
			reportes.GET("/:id", h.GetByID)
			reportes.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso("reportes", "editar"), h.Update)
			reportes.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso("reportes", "eliminar"), h.Delete)
			// Comentarios
			reportes.POST("/:id/comentarios", ch.Comentar)
			reportes.GET("/:id/comentarios", ch.Listar)
			reportes.POST("/:id/comentarios/:comentario_id/responder", ch.Responder)
			reportes.DELETE("/:id/comentarios/:comentario_id", ch.Eliminar)
			// Likes
			reportes.POST("/:id/likes", lh.Toggle)
			reportes.GET("/:id/likes", lh.GetLikes)
		}

		// Likes de comentarios
		comentarios := api.Group("/comentarios")
		{
			comentarios.POST("/:comentario_id/likes", lch.Toggle)
			comentarios.GET("/:comentario_id/likes", lch.GetLikes)
		}

		usuarios := api.Group("/usuarios")
		{
			usuarios.POST("", uh.Register)
			usuarios.GET("", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "leer"), uh.GetAll)
			usuarios.GET("/stats", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "leer"), uh.GetStats)
			usuarios.GET("/:id", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "leer"), uh.GetByID)
			usuarios.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "editar"), uh.Update)
			usuarios.PUT("/:id/permisos", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "editar"), uh.UpdatePermisos)
			usuarios.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso("usuarios", "eliminar"), uh.Delete)
			// Historial de likes del usuario
			usuarios.GET("/:id/likes", lh.LikesPorUsuario)
			// Posts creados por el usuario
			usuarios.GET("/:id/reportes", h.GetByUsuario)
		}

		// Solicitudes de desbaneo — usuario baneado (requiere JWT)
		r.POST("/solicitudes-desbaneo", middleware.JWTAuth(), sdh.Crear)
		r.GET("/solicitudes-desbaneo/mia", middleware.JWTAuth(), sdh.GetMia)

		// Solicitudes de desbaneo — admin/moderador
		solicitudes := api.Group("/solicitudes-desbaneo")
		{
			solicitudes.GET("", middleware.JWTAuth(), middleware.RequierePermiso("moderacion", "leer"), sdh.GetAll)
			solicitudes.PUT("/:id/resolver", middleware.JWTAuth(), middleware.RequierePermiso("moderacion", "editar"), sdh.Resolver)
		}
	}

	return r
}
