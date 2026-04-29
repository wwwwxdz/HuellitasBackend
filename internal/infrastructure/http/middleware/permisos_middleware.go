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

