package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type permisoEntry struct {
	Vista    string   `json:"vista"`
	Acciones []string `json:"acciones"`
}

// RequierePermiso verifica que el usuario tenga la vista+accion requerida.
// El admin siempre tiene acceso completo sin importar sus permisos.
func RequierePermiso(vista, accion string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rol, _ := c.Get("rol")
		if rol == "admin" {
			c.Next()
			return
		}

		permisosRaw, exists := c.Get("permisos")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "sin permisos"})
			return
		}

		// Los permisos vienen del JWT como interface{}, los re-serializamos
		raw, err := json.Marshal(permisosRaw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permisos inválidos"})
			return
		}

		var permisos []permisoEntry
		if err := json.Unmarshal(raw, &permisos); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permisos inválidos"})
			return
		}

		for _, p := range permisos {
			if p.Vista == vista {
				for _, a := range p.Acciones {
					if a == accion {
						c.Next()
						return
					}
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "no tienes permiso para realizar esta acción",
		})
	}
}
