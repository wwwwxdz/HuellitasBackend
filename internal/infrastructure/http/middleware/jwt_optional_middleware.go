package middleware

import (
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTOptional extrae los datos del usuario del token JWT si está presente,
// pero NO bloquea la petición si no hay token o es inválido.
// Útil para endpoints públicos que necesitan saber quién es el usuario
// (ej. para marcar si ya dio like) pero que también funcionan sin autenticación.
func JWTOptional() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if t := c.Query("token"); t != "" {
			tokenStr = t
		}

		if tokenStr == "" {
			c.Next()
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			// Token inválido → ignorar, seguir sin usuario
			c.Next()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.Next()
			return
		}

		// Setear los datos del usuario en el contexto
		c.Set("id_usuario", claims["id_usuario"])
		c.Set("email", claims["email"])
		c.Set("rol", claims["rol"])
		c.Set("permisos", claims["permisos"])

		c.Next()
	}
}
