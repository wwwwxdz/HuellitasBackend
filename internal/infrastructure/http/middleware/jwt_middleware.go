package middleware

import (
	"context"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type banCacheEntry struct {
	banned    bool
	expiresAt time.Time
}

var (
	banCheckerRepo repository.UsuarioRepository
	banCacheMu     sync.RWMutex
	banCache       = make(map[string]banCacheEntry)
	banCacheTTL    = 15 * time.Second
)

// InitBanChecker registra el repositorio de usuarios para verificar baneos en tiempo real con caché corto.
func InitBanChecker(userRepo repository.UsuarioRepository) {
	banCheckerRepo = userRepo
}

// InvalidateBanCache invalida inmediatamente el estado cacheado de un usuario (al banear/desbanear).
func InvalidateBanCache(idUsuario string) {
	if idUsuario == "" {
		return
	}
	banCacheMu.Lock()
	delete(banCache, idUsuario)
	banCacheMu.Unlock()
}

func isUserBannedLive(ctx context.Context, idUsuario string, claimBanned bool) bool {
	if banCheckerRepo == nil || idUsuario == "" {
		return claimBanned
	}

	now := time.Now()
	banCacheMu.RLock()
	if entry, ok := banCache[idUsuario]; ok && now.Before(entry.expiresAt) {
		banCacheMu.RUnlock()
		return entry.banned
	}
	banCacheMu.RUnlock()

	user, err := banCheckerRepo.GetBasicByID(ctx, idUsuario)
	if err != nil || user == nil {
		return claimBanned
	}

	banCacheMu.Lock()
	banCache[idUsuario] = banCacheEntry{
		banned:    user.EstaBaneado,
		expiresAt: now.Add(banCacheTTL),
	}
	banCacheMu.Unlock()

	return user.EstaBaneado
}

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		isWSPath := strings.HasSuffix(c.Request.URL.Path, "/ws")

		// 1. En WebSockets, priorizar ticket efímero de un solo uso (?ticket=...) para no exponer el JWT en URLs/logs
		if isWSPath {
			if ticket := c.Query("ticket"); ticket != "" {
				claims, ok := ws.ConsumeTicket(ticket)
				if !ok {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "ticket de WebSocket inválido o expirado"})
					return
				}

				estaBaneado := isUserBannedLive(c.Request.Context(), claims.IDUsuario, claims.EstaBaneado)
				if estaBaneado {
					c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
						"error":  "usuario baneado",
						"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
					})
					return
				}

				c.Set("id_usuario", claims.IDUsuario)
				c.Set("email", claims.Email)
				c.Set("rol", claims.Rol)
				c.Set("permisos", claims.Permisos)
				c.Set("esta_baneado", estaBaneado)
				c.Next()
				return
			}
		}

		// 2. Soportar Bearer por header (REST) y, solo por retrocompatibilidad en /ws, query param ?token=
		var tokenStr string
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if isWSPath {
			if t := c.Query("token"); t != "" {
				tokenStr = t
			}
		}

		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "configuración de autenticación inválida"})
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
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

		idUsuario, _ := claims["id_usuario"].(string)
		claimBanned, _ := claims["esta_baneado"].(bool)
		estaBaneado := isUserBannedLive(c.Request.Context(), idUsuario, claimBanned)

		c.Set("id_usuario", idUsuario)
		c.Set("email", claims["email"])
		c.Set("rol", claims["rol"])
		c.Set("permisos", claims["permisos"])
		c.Set("esta_baneado", estaBaneado)

		// Si el usuario está baneado, SOLO puede acceder a los endpoints de desbaneo y /auth/me
		if estaBaneado {
			path := c.Request.URL.Path
			if !strings.Contains(path, "/solicitudes-desbaneo") && !strings.Contains(path, "/auth/me") {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":  "usuario baneado",
					"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
				})
				return
			}
		}

		c.Next()
	}
}
