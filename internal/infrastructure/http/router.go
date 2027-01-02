package http

import (
	"os"
	"strings"

	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/http/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(h *handlers.ReporteMascotaHandler, uh *handlers.UsuarioHandler, ah *handlers.AuthHandler, ch *handlers.ComentarioHandler, lh *handlers.LikeHandler, lch *handlers.LikeComentarioHandler, sdh *handlers.SolicitudDesbaneoHandler, amh *handlers.AmistadHandler, chh *handlers.ChatHandler, mh *handlers.ModeracionHandler, dh *handlers.DenunciaHandler, nh *handlers.NotificacionHandler, rh *handlers.RoleHandler, eh *handlers.EspecieHandler, rzh *handlers.RazaHandler, colh *handlers.ColorHandler, tamh *handlers.TamanioHandler, pelh *handlers.PelajeHandler, loch *handlers.LocationHandler, avh *handlers.AvistamientoHandler, coleh *handlers.ColeccionHandler, orgh *handlers.OrganizacionHandler, evh *handlers.EventoHandler, iah *handlers.IAHandler, sch *handlers.SystemConfigHandler, uph *handlers.UploadHandler, hh *handlers.HealthHandler, userRepo repository.UsuarioRepository, orgRepo repository.OrganizacionRepository) *gin.Engine {
	r := gin.Default()
	r.RedirectTrailingSlash = false

	// Configuración de CORS dinámica y flexible para desarrollo y producción
	allowedOriginsEnv := os.Getenv("ALLOWED_ORIGINS")
	var allowedOrigins []string
	if allowedOriginsEnv != "" {
		allowedOrigins = strings.Split(allowedOriginsEnv, ",")
		for i, origin := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(origin)
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			// Normalizar origin eliminando barra al final si estuviese presente
			cleanOrigin := strings.TrimSuffix(origin, "/")

			// 1. Permitir siempre entornos de desarrollo local en cualquier puerto
			if strings.HasPrefix(cleanOrigin, "http://localhost:") || 
			   strings.HasPrefix(cleanOrigin, "http://127.0.0.1:") || 
			   strings.HasPrefix(cleanOrigin, "http://192.168.") {
				return true
			}

			// 2. Permitir cualquier dominio o subdominio en Netlify (.netlify.app)
			if strings.HasSuffix(cleanOrigin, ".netlify.app") {
				return true
			}

			// 3. Permitir orígenes configurados explícitamente en el entorno
			for _, o := range allowedOrigins {
				cleanAllowed := strings.TrimSuffix(o, "/")
				if cleanAllowed == cleanOrigin || cleanAllowed == "*" {
					return true
				}
			}

			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With", "Access-Control-Allow-Origin", "X-Organization-ID"},
		ExposeHeaders:    []string{"Content-Length", "X-Total-Count", "X-Page", "X-Limit", "Retry-After"},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}))


	// Healthcheck público para Dokploy / Docker / Render
	r.GET("/health", hh.Check)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Inicializar verificación de baneos en tiempo real para JWTAuth
	middleware.InitBanChecker(userRepo)

	api := r.Group("/api/v1")
	api.GET("/health", hh.Check)
	likeRateLimit := middleware.RateLimitLikes()
	mensajeRateLimit := middleware.RateLimitMensajes()
	authRateLimit := middleware.RateLimitAuth()
	authCodesRateLimit := middleware.RateLimitAuthCodes()
	orgStrict := middleware.ResolveActiveOrganizacion(orgRepo, true)
	orgOptional := middleware.ResolveActiveOrganizacion(orgRepo, false)
	{
		// Auth
		auth := api.Group("/auth")
		{
			auth.POST("/login", authRateLimit, ah.Login)
			auth.POST("/google", authRateLimit, ah.GoogleLogin)
			auth.POST("/facebook", authRateLimit, ah.FacebookLogin)
			auth.POST("/refresh", authRateLimit, ah.Refresh)
			auth.POST("/request-code", authCodesRateLimit, uh.RequestCode)
			auth.POST("/reset-password", authCodesRateLimit, uh.ResetPasswordWithCode)
			auth.POST("/request-register-code", authCodesRateLimit, uh.RequestRegisterCode)
			auth.POST("/register-with-code", authCodesRateLimit, uh.RegisterWithCode)
			auth.GET("/me", middleware.JWTAuth(), ah.Me)
			auth.POST("/logout", middleware.JWTAuth(), ah.Logout)
			auth.POST("/heartbeat", middleware.JWTAuth(), ah.Heartbeat)
			auth.POST("/ws-ticket", middleware.JWTAuth(), ah.IssueWSTicket)
		}

		// Uploads firmados (Cloudinary)
		uploads := api.Group("/uploads")
		uploads.Use(middleware.JWTAuth())
		{
			uploads.POST("/cloudinary-signature", uph.GetCloudinarySignature)
		}

		reportes := api.Group("/reportes")
		{
			reportes.POST("", middleware.JWTAuth(), orgStrict, middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "reportes", "crear"), h.Create)
			reportes.GET("", middleware.JWTOptional(), orgOptional, h.GetAll)
			reportes.GET("/mapa", middleware.JWTOptional(), h.GetMapPoints)
			reportes.GET("/stats", h.GetStats)
			reportes.GET("/ranking", h.GetRanking)
			reportes.POST("/:id/view", h.RegistrarVista)
			reportes.GET("/:id", h.GetByID)
			reportes.GET("/:id/historial", h.GetHistorial)
			reportes.PUT("/:id", middleware.JWTAuth(), h.Update)
			reportes.POST("/:id/reunir", middleware.JWTAuth(), h.MarcarReunido)
			reportes.DELETE("/:id", middleware.JWTAuth(), h.Delete)
			reportes.DELETE("/bulk", middleware.JWTAuth(), h.DeleteBulk)
			// Comentarios
			reportes.POST("/:id/comentarios", middleware.JWTAuth(), orgStrict, middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "comentarios", "crear"), ch.Comentar)
			reportes.GET("/:id/comentarios", middleware.JWTOptional(), orgOptional, ch.Listar)
			reportes.POST("/:id/comentarios/:comentario_id/responder", middleware.JWTAuth(), orgStrict, middleware.CheckRestricciones(userRepo), middleware.RequierePermiso(userRepo, "comentarios", "crear"), ch.Responder)
			reportes.DELETE("/:id/comentarios/:comentario_id", middleware.JWTAuth(), ch.Eliminar)
			// Likes
			reportes.POST("/:id/likes", middleware.JWTAuth(), orgStrict, likeRateLimit, lh.Toggle)
			reportes.GET("/:id/likes", middleware.JWTOptional(), orgOptional, lh.GetLikes)
			// Compartir (reposts)
			reportes.POST("/:id/compartir", middleware.JWTAuth(), h.Compartir)
			reportes.DELETE("/:id/compartir", middleware.JWTAuth(), h.Descompartir)
			// Guardados / Marcadores
			reportes.POST("/:id/guardar", middleware.JWTAuth(), coleh.GuardarReporte)
			reportes.PUT("/:id/guardar", middleware.JWTAuth(), coleh.MoverGuardado)
			reportes.DELETE("/:id/guardar", middleware.JWTAuth(), coleh.QuitarGuardado)
			reportes.GET("/:id/guardar", middleware.JWTOptional(), coleh.EstadoGuardado)
			// Avistamientos
			reportes.POST("/:id/avistamientos", middleware.JWTAuth(), avh.Create)
			reportes.GET("/:id/avistamientos", middleware.JWTOptional(), avh.GetByReporte)
		}

		// Likes de comentarios
		comentarios := api.Group("/comentarios")
		{
			comentarios.POST("/:comentario_id/likes", middleware.JWTAuth(), orgStrict, likeRateLimit, lch.Toggle)
			comentarios.GET("/:comentario_id/likes", middleware.JWTOptional(), orgOptional, lch.GetLikes)
		}

		usuarios := api.Group("/usuarios")
		{
			usuarios.POST("", middleware.JWTOptional(), authRateLimit, uh.Register)
			usuarios.GET("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetAll)
			usuarios.GET("/menciones", middleware.JWTAuth(), uh.SearchMentions)
			usuarios.GET("/me/ajustes", middleware.JWTAuth(), uh.GetMisAjustes)
			usuarios.PUT("/me/ajustes", middleware.JWTAuth(), uh.UpdateMisAjustes)
			usuarios.GET("/me/notificaciones-preferencias", middleware.JWTAuth(), uh.GetMisPreferenciasNotificacion)
			usuarios.PUT("/me/notificaciones-preferencias", middleware.JWTAuth(), uh.UpdateMisPreferenciasNotificacion)
			usuarios.GET("/stats", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetStats)
			usuarios.GET("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetByID)
			usuarios.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "editar"), uh.Update)
			usuarios.PUT("/:id/password", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "editar"), uh.UpdatePassword)
			usuarios.PUT("/:id/permisos", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), uh.UpdatePermisos)
			usuarios.PUT("/fcm-token", middleware.JWTAuth(), uh.UpdateFCMToken)
			usuarios.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "eliminar"), uh.Delete)
			// Posts creados por el usuario
			usuarios.GET("/:id/reportes", h.GetByUsuario)
			// Likes dados por el usuario
			usuarios.GET("/:id/likes", middleware.JWTAuth(), lh.LikesPorUsuario)
			// Posts compartidos por el usuario (reposts)
			usuarios.GET("/:id/compartidos", middleware.JWTAuth(), h.CompartidosPorUsuario)
			// Colecciones del usuario
			usuarios.GET("/:id/colecciones", middleware.JWTOptional(), coleh.ListarColeccionesUsuario)
			// Historial de actividad y auditoría
			usuarios.GET("/:id/actividad", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "usuarios", "leer"), uh.GetActividad)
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
		chats.Use(middleware.JWTAuth(), orgOptional)
		{
			chats.POST("", middleware.CheckRestricciones(userRepo), chh.ObtenerOCrearChat)
			chats.GET("", chh.GetMisChats)
			chats.GET("/unread-count", chh.GetUnreadCount)
			chats.GET("/:id/mensajes", middleware.CheckRestricciones(userRepo), chh.GetMensajes)
			chats.POST("/:id/mensajes", middleware.CheckRestricciones(userRepo), mensajeRateLimit, chh.EnviarMensaje)
			chats.PUT("/:id/leidos", chh.MarcarLeidos)
			chats.DELETE("/:id", chh.OcultarChat)
			// WebSocket — el JWT se pasa como query param ?token=...
			chats.GET("/:id/ws", chh.ConectarWS)
		}

		avistamientos := api.Group("/avistamientos")
		avistamientos.Use(middleware.JWTAuth())
		{
			avistamientos.PUT("/:id/estado", avh.UpdateEstado)
			avistamientos.DELETE("/:id", avh.Delete)
		}

		// Moderación — solo moderadores y admins
		moderacion := api.Group("/moderacion")
		moderacion.Use(middleware.JWTAuth())
		{
			moderacion.POST("/acciones", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), mh.EjecutarAccion)
			moderacion.GET("/acciones", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), mh.GetAll)
			moderacion.GET("/acciones/:id", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), mh.GetByID)
			moderacion.PUT("/acciones/:id/revertir", middleware.RequierePermiso(userRepo, "mod_contenido", "revertir"), mh.RevertirAccion)
			moderacion.DELETE("/acciones/:id", middleware.RequierePermiso(userRepo, "mod_contenido", "eliminar"), mh.EliminarAccion)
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
		notificaciones.Use(middleware.JWTAuth(), orgOptional)
		{
			notificaciones.GET("", nh.GetMisNotificaciones)
			notificaciones.GET("/unread-count", nh.GetConteoNoLeidas)
			notificaciones.PUT("/marcar-leida/:id", nh.MarcarLeida)
			notificaciones.PUT("/marcar-todas-leidas", nh.MarcarTodasLeidas)
			notificaciones.DELETE("/limpiar-todas", nh.OcultarTodas)
			notificaciones.DELETE("/:id", nh.Ocultar)
			notificaciones.DELETE("/hard-delete/:id", nh.Eliminar)
			notificaciones.GET("/ws", nh.ConectarWS)
		}

		// Maestros (Especies y Razas)
		especies := api.Group("/especies")
		{
			especies.GET("", eh.GetAll)
			especies.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), eh.Create)
			especies.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), eh.Update)
			especies.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), eh.Delete)
		}

		razas := api.Group("/razas")
		{
			razas.GET("", rzh.GetAll)
			razas.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), rzh.Create)
			razas.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), rzh.Update)
			razas.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), rzh.Delete)
		}

		colores := api.Group("/colores")
		{
			colores.GET("", colh.GetAll)
			colores.GET("/:id", colh.GetByID)
			colores.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), colh.Create)
			colores.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), colh.Update)
			colores.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), colh.Delete)
		}

		tamanios := api.Group("/tamanios")
		{
			tamanios.GET("", tamh.GetAll)
			tamanios.GET("/:id", tamh.GetByID)
			tamanios.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), tamh.Create)
			tamanios.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), tamh.Update)
			tamanios.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), tamh.Delete)
		}

		pelajes := api.Group("/pelajes")
		{
			pelajes.GET("", pelh.GetAll)
			pelajes.GET("/:id", pelh.GetByID)
			pelajes.POST("", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), pelh.Create)
			pelajes.PUT("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), pelh.Update)
			pelajes.DELETE("/:id", middleware.JWTAuth(), middleware.RequierePermiso(userRepo, "permisos", "editar"), pelh.Delete)
		}

		// Ubicación / Geocoding
		location := api.Group("/location")
		{
			location.GET("/reverse", loch.ReverseGeocode)
			location.GET("/ip", loch.GetLocationByIP)
		}

		// Colecciones de guardados
		colecciones := api.Group("/colecciones")
		{
			colecciones.POST("", middleware.JWTAuth(), coleh.CrearColeccion)
			colecciones.GET("", middleware.JWTAuth(), coleh.ListarMisColecciones)
			colecciones.GET("/:id", middleware.JWTOptional(), coleh.ObtenerColeccion)
			colecciones.PUT("/:id", middleware.JWTAuth(), coleh.ActualizarColeccion)
			colecciones.DELETE("/:id", middleware.JWTAuth(), coleh.EliminarColeccion)
			colecciones.GET("/:id/guardados", middleware.JWTOptional(), coleh.ListarGuardadosColeccion)
		}

		// Guardados / Marcadores
		guardados := api.Group("/guardados")
		guardados.Use(middleware.JWTAuth())
		{
			guardados.GET("", coleh.ListarGuardados)
		}

		// Organizaciones Aliadas (Veterinarias, Albergues, Colectivos)
		organizaciones := api.Group("/organizaciones")
		{
			organizaciones.GET("", orgh.ListarPublicas)
			organizaciones.POST("/solicitud", middleware.JWTAuth(), middleware.CheckRestricciones(userRepo), orgh.CrearSolicitud)
			organizaciones.GET("/mis-organizaciones", middleware.JWTAuth(), orgh.ListarMisOrganizaciones)
			organizaciones.GET("/invitaciones", middleware.JWTAuth(), orgh.ListarMisInvitaciones)
			organizaciones.GET("/invitaciones/:inv_id", middleware.JWTAuth(), orgh.ObtenerInvitacion)
			organizaciones.POST("/invitaciones/:inv_id/responder", middleware.JWTAuth(), orgh.ResponderInvitacion)
			organizaciones.PATCH("/:id", middleware.JWTAuth(), orgh.Actualizar)
			organizaciones.GET("/:id/miembros", middleware.JWTAuth(), orgh.ListarMiembros)
			organizaciones.POST("/:id/miembros", middleware.JWTAuth(), orgh.AgregarMiembro)
			organizaciones.POST("/:id/miembros/invitar", middleware.JWTAuth(), orgh.InvitarMiembro)
			organizaciones.PATCH("/:id/miembros/:user_id", middleware.JWTAuth(), orgh.ActualizarRolMiembro)
			organizaciones.DELETE("/:id/miembros/:user_id", middleware.JWTAuth(), orgh.EliminarMiembro)
			organizaciones.GET("/:id/invitaciones", middleware.JWTAuth(), orgh.ListarInvitacionesOrganizacion)
			organizaciones.DELETE("/:id/invitaciones/:inv_id", middleware.JWTAuth(), orgh.CancelarInvitacion)
			organizaciones.POST("/:id/transferir-propiedad", middleware.JWTAuth(), orgh.TransferirPropiedad)
			organizaciones.GET("/:id/reportes", middleware.JWTOptional(), orgOptional, h.GetByOrganizacion)
			organizaciones.POST("/:id/eventos", middleware.JWTAuth(), middleware.CheckRestricciones(userRepo), evh.CrearEvento)
			organizaciones.GET("/:id", middleware.JWTOptional(), orgh.ObtenerPorSlug)
		}

		// Eventos y Campañas Solidarias (Esterilización, Vacunación, Caritativos, Adopciones)
		eventos := api.Group("/eventos")
		{
			eventos.GET("", middleware.JWTOptional(), evh.ListarEventos)
			eventos.GET("/:id", middleware.JWTOptional(), evh.ObtenerPorID)
			eventos.GET("/:id/historial", middleware.JWTOptional(), evh.ObtenerHistorial)
			eventos.PATCH("/:id", middleware.JWTAuth(), evh.ActualizarEvento)
			eventos.DELETE("/:id", middleware.JWTAuth(), evh.EliminarEvento)
		}

		// Inteligencia Artificial (búsqueda visual pgvector + VLM)
		ia := api.Group("/ia")
		ia.Use(middleware.JWTAuth())
		{
			ia.POST("/comparar", iah.Comparar)
			ia.GET("/cuota", iah.GetCuota)
			ia.GET("/historial", iah.GetHistorial)
			ia.POST("/indexar-pendientes", middleware.RequierePermiso(userRepo, "dashboard", "leer"), iah.IndexarPendientes)
		}

		// Configuración del sistema (flags globales como autopublicación en Facebook)
		configuracion := api.Group("/configuracion")
		configuracion.Use(middleware.JWTAuth())
		{
			configuracion.GET("/facebook", sch.GetFacebookAutoPublish)
			configuracion.PUT("/facebook", sch.UpdateFacebookAutoPublish)
		}

		// Admin
		admin := api.Group("/admin")
		admin.Use(middleware.JWTAuth())
		{
			admin.GET("/stats", middleware.RequierePermiso(userRepo, "dashboard", "leer"), h.GetAdminStats)
			admin.GET("/organizaciones", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), orgh.ListarAdmin)
			admin.PATCH("/organizaciones/:id/revisar", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), orgh.RevisarSolicitud)
			admin.GET("/eventos", middleware.RequierePermiso(userRepo, "mod_contenido", "leer"), evh.ListarAdmin)
			admin.PATCH("/eventos/:id/estado", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), evh.AdminActualizarEstado)
			admin.DELETE("/eventos/:id", middleware.RequierePermiso(userRepo, "mod_contenido", "ejecutar"), evh.AdminEliminar)
		}
	}

	return r
}
