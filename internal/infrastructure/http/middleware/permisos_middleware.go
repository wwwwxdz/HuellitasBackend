package middleware

import (
	"mascotas/internal/domain/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequierePermiso verifica en TIEMPO REAL que el usuario tenga la vista+accion requerida consultando la DB.
func RequierePermiso(userRepo repository.UsuarioRepository, vista, accion string) gin.HandlerFunc {
	return func(c *gin.Context) {
		idUsuario, exists := c.Get("id_usuario")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
			return
		}

		// Consultar usuario en la base de datos para tener permisos actualizados
		usuario, err := userRepo.GetByID(c.Request.Context(), idUsuario.(string))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "usuario no encontrado"})
			return
		}

		// Si el propio usuario intenta leer o editar su propio perfil, permitimos
		// el acceso sin requerir permisos administrativos.
		if vista == "usuarios" && (accion == "leer" || accion == "editar") {
			targetID := c.Param("id")
			if targetID != "" && targetID == idUsuario.(string) {
				c.Next()
				return
			}
		}

		// El método HasPermission centraliza la lógica de Admin, Restricciones y Roles
		if !usuario.HasPermission(vista, accion) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "no tienes permiso para realizar esta acción",
			})
			return
		}

		c.Next()
	}
}

// RequiereAlMenosUnPermiso verifica que el usuario tenga al menos uno de los pares vista/accion proporcionados
func RequiereAlMenosUnPermiso(userRepo repository.UsuarioRepository, permisos ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		idUsuario, exists := c.Get("id_usuario")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
			return
		}

		usuario, err := userRepo.GetByID(c.Request.Context(), idUsuario.(string))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "usuario no encontrado"})
			return
		}

		// permisos viene como ["vista1", "accion1", "vista2", "accion2", ...]
		for i := 0; i < len(permisos); i += 2 {
			vista := permisos[i]
			accion := permisos[i+1]
			if usuario.HasPermission(vista, accion) {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "no tienes permiso para realizar esta acción",
		})
	}
}

