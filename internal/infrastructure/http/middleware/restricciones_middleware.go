package middleware

import (
	"mascotas/internal/domain/repository"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func CheckRestricciones(userRepo repository.UsuarioRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idUsuario, exists := c.Get("id_usuario")
		if !exists {
			c.Next()
			return
		}

		// Determinar el tipo de restricción a verificar según la ruta
		path := c.Request.URL.Path
		method := c.Request.Method
		var tipoRequerido string

		cleanPath := strings.TrimSuffix(path, "/")
		if method == http.MethodPost {
			if strings.Contains(cleanPath, "/comentarios") {
				tipoRequerido = "comentario"
			} else if strings.Contains(cleanPath, "/chats") {
				tipoRequerido = "chat"
			} else if strings.HasPrefix(cleanPath, "/api/v1/organizaciones") {
				tipoRequerido = "publicacion"
			} else if strings.HasPrefix(cleanPath, "/api/v1/reportes") && !strings.Contains(cleanPath, "/likes") {
				// Es una creación de reporte (post)
				if cleanPath == "/api/v1/reportes" {
					tipoRequerido = "publicacion"
				}
			}
		} else if method == http.MethodGet {
			if strings.Contains(cleanPath, "/chats/") && strings.HasSuffix(cleanPath, "/mensajes") {
				tipoRequerido = "chat"
			}
		}

		if tipoRequerido == "" {
			c.Next()
			return
		}

		// Consultar el usuario ligero (sin conteos pesados) y memorizar en el request para RequierePermiso
		usuario, err := getAuthUsuario(c, userRepo, idUsuario.(string))
		if err != nil {
			c.Next()
			return
		}

		if usuario.EstaBaneado {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "usuario baneado",
				"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
			})
			return
		}

		if det, restricted := usuario.Restricciones.GetActiveRestriccion(tipoRequerido); restricted {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":         "acción restringida",
				"message":       "Tienes una restricción temporal para realizar esta acción debido a reportes previos.",
				"tipo":          tipoRequerido,
				"motivo":        det.Motivo,
				"baneado_hasta": det.BaneadoHasta.Format(time.RFC3339),
				"baneado_en":    det.BaneadoEn.Format(time.RFC3339),
			})
			return
		}

		c.Next()
	}
}
