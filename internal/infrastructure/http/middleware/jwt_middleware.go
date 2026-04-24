package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Soportar token por header (REST) o por query param (WebSocket)
		var tokenStr string
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if t := c.Query("token"); t != "" {
			tokenStr = t
		}

		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token malformado"})
			return
		}

		estaBaneado, _ := claims["esta_baneado"].(bool)
		c.Set("id_usuario", claims["id_usuario"])
		c.Set("email", claims["email"])
		c.Set("rol", claims["rol"])
		c.Set("permisos", claims["permisos"])
		c.Set("esta_baneado", estaBaneado)

		// Si el usuario está baneado, SOLO puede acceder a los endpoints de desbaneo
		if estaBaneado {
			path := c.Request.URL.Path
			// Permitimos: POST /api/v1/solicitudes-desbaneo y GET /api/v1/solicitudes-desbaneo/mia
			// También permitimos /auth/me para que el front sepa que está baneado
			if !strings.Contains(path, "/solicitudes-desbaneo") && !strings.Contains(path, "/auth/me") {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "usuario baneado",
					"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
				})
				return
			}
		}

		c.Next()
	}
}
