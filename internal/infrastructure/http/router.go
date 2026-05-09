package http

import (
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/http/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(h *handlers.ReporteMascotaHandler, uh *handlers.UsuarioHandler, ah *handlers.AuthHandler, ch *handlers.ComentarioHandler, lh *handlers.LikeHandler, lch *handlers.LikeComentarioHandler, sdh *handlers.SolicitudDesbaneoHandler, amh *handlers.AmistadHandler, chh *handlers.ChatHandler, mh *handlers.ModeracionHandler, dh *handlers.DenunciaHandler, nh *handlers.NotificacionHandler, rh *handlers.RoleHandler, eh *handlers.EspecieHandler, rzh *handlers.RazaHandler, userRepo repository.UsuarioRepository) *gin.Engine {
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
	r.POST("/auth/request-code", uh.RequestCode)
	r.POST("/auth/reset-password", uh.ResetPasswordWithCode)
	r.POST("/auth/request-register-code", uh.RequestRegisterCode)
	r.POST("/auth/register-with-code", uh.RegisterWithCode)
	r.GET("/auth/me", middleware.JWTAuth(), ah.Me)
	r.POST("/auth/logout", middleware.JWTAuth(), ah.Logout)
	r.POST("/auth/heartbeat", middleware.JWTAuth(), ah.Heartbeat)

	api := r.Group("/api/v1")
	{
		reportes := api.Group("/reportes")
		{
			reportes.POST("", middleware.JWTAuth(), middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "reportes", "crear"), h.Create)
			reportes.GET("", middleware.JWTOptional(), h.GetAll)
			reportes.GET("/stats", h.GetStats)
			reportes.GET("/:id", h.GetByID)
			reportes.GET("/:id/historial", h.GetHistorial)
			reportes.PUT("/:id", middleware.JWTAuth(), h.Update)
			reportes.DELETE("/:id", middleware.JWTAuth(), h.Delete)
			// Comentarios
			reportes.POST("/:id/comentarios", middleware.JWTAuth(), middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "comentarios", "crear"), ch.Comentar)
			reportes.GET("/:id/comentarios", ch.Listar)
			reportes.POST("/:id/comentarios/:comentario_id/responder", middleware.JWTAuth(), middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "comentarios", "crear"), ch.Responder)
			reportes.DELETE("/:id/comentarios/:comentario_id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "comentarios", "eliminar"), ch.Eliminar)
			// Likes
			reportes.POST("/:id/likes", middleware.JWTAuth(), lh.Toggle)
			reportes.GET("/:id/likes", middleware.JWTOptional(), lh.GetLikes)
		}

		// Likes de comentarios
		comentarios := api.Group("/comentarios")
		{
			comentarios.POST("/:comentario_id/likes", middleware.JWTAuth(), lch.Toggle)
			comentarios.GET("/:comentario_id/likes", middleware.JWTOptional(), lch.GetLikes)
		}

		usuarios := api.Group("/usuarios")
		{
			usuarios.POST("", uh.Register)
			usuarios.GET("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetAll)
			usuarios.GET("/menciones", middleware.JWTAuth(), uh.SearchMentions)
			usuarios.GET("/stats", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetStats)
			usuarios.GET("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetByID)
			usuarios.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "editar"), uh.Update)
			usuarios.PUT("/:id/password", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "editar"), uh.UpdatePassword)
			usuarios.PUT("/:id/permisos", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), uh.UpdatePermisos)
			usuarios.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "eliminar"), uh.Delete)
			// Posts creados por el usuario
			usuarios.GET("/:id/reportes", h.GetByUsuario)
			// Likes dados por el usuario
			usuarios.GET("/:id/likes", middleware.JWTAuth(), lh.LikesPorUsuario)
		}

		roles := api.Group("/roles")
		roles.Use(middleware.JWTAuth())
		{
			roles.GET("", middleware.RequiereAlMenosUnPermiso(userRepo, "permisos", "leer", "usuarios", "leer"), rh.GetAll)
			roles.POST("", middleware.RequierePermiso(userRepo, "permisos", "editar"), rh.Create)
			roles.PUT("/:id", middleware.RequierePermiso(userRepo, "permisos", "editar"), rh.Update)
			roles.DELETE("/:id", middleware.RequierePermiso(userRepo, "permisos", "editar"), rh.Delete)
		}

		solicitudes := api.Group("/solicitudes-desbaneo")
		{
			solicitudes.POST("", middleware.JWTAuth(), sdh.Crear)
			solicitudes.GET("/mia", middleware.JWTAuth(), sdh.GetMia)
			solicitudes.GET("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "mod_desbaneos", "leer"), sdh.GetAll)
			solicitudes.PUT("/:id/resolver", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "mod_desbaneos", "editar"), sdh.Resolver)
		}

		amistades := api.Group("/amistades")
		amistades.Use(middleware.JWTAuth())
		{
			amistades.GET("", amh.GetAmigos)
			amistades.POST("/solicitar", amh.EnviarSolicitud)
			amistades.GET("/solicitudes/recibidas", amh.GetSolicitudesRecibidas)
			amistades.GET("/solicitudes/enviadas", amh.GetSolicitudesEnviadas)
			amistades.GET("/estado/:id", amh.GetEstadoConUsuario)
			amistades.PUT("/:id/aceptar", amh.Aceptar)
			amistades.PUT("/:id/rechazar", amh.Rechazar)
			amistades.DELETE("/:id", amh.Eliminar)
		}

		chats := api.Group("/chats")
		chats.Use(middleware.JWTAuth())
		{
			chats.POST("", middleware.CheckRestricciones(userRepo), chh.ObtenerOCrearChat)
			chats.GET("", chh.GetMisChats)
			chats.GET("/:id/mensajes", chh.GetMensajes)
			chats.POST("/:id/mensajes", middleware.CheckRestricciones(userRepo), chh.EnviarMensaje)
			chats.PUT("/:id/leidos", chh.MarcarLeidos)
			chats.DELETE("/:id", chh.OcultarChat)
			// WebSocket — el JWT se pasa como query param ?token=...
			chats.GET("/:id/ws", chh.ConectarWS)
		}

		// Moderación — solo moderadores y admins
		moderacion := api.Group("/moderacion")
		moderacion.Use(middleware.JWTAuth())
		{
			moderacion.POST("/acciones", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), mh.EjecutarAccion)
			moderacion.GET("/acciones", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), mh.GetAll)
			moderacion.GET("/acciones/:id", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), mh.GetByID)
			moderacion.PUT("/acciones/:id/revertir", middleware.RequierePermiso(userRepo, "mod_contenido", "revertir"), mh.RevertirAccion)
		}

		// Denuncias — cualquier usuario autenticado puede crear, solo staff puede leer/gestionar
		denuncias := api.Group("/denuncias")
		denuncias.Use(middleware.JWTAuth())
		{
			denuncias.POST("", dh.Crear)
			denuncias.GET("", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), dh.GetAll)
			denuncias.GET("/:id", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), dh.GetByID)
			denuncias.PUT("/:id/estado", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), dh.UpdateEstado)
		}

		// Notificaciones
		notificaciones := api.Group("/notificaciones")
		notificaciones.Use(middleware.JWTAuth())
		{
			notificaciones.GET("", nh.GetMisNotificaciones)
			notificaciones.GET("/unread-count", nh.GetConteoNoLeidas)
			notificaciones.PUT("/marcar-leida/:id", nh.MarcarLeida)
			notificaciones.PUT("/marcar-todas-leidas", nh.MarcarTodasLeidas)
			notificaciones.GET("/ws", nh.ConectarWS)
		}

		// Maestros (Especies y Razas)
		especies := api.Group("/especies")
		{
			especies.GET("", eh.GetAll)
			especies.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), eh.Create)
			especies.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), eh.Delete)
		}

		razas := api.Group("/razas")
		{
			razas.GET("", rzh.GetAll)
			razas.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), rzh.Create)
			razas.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), rzh.Delete)
		}
	}

	return r
}
