package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	likeSpamBlockDuration = 10 * time.Minute
	likeSpamWarningGrace  = 2 * time.Minute
)

type rateBucket struct {
	count        int
	resetAt      time.Time
	warnedUntil  time.Time
	blockedUntil time.Time
}

type RateLimiter struct {
	mu            sync.Mutex
	buckets       map[string]*rateBucket
	limit         int
	window        time.Duration
	blockDuration time.Duration
}

// NewRateLimiter crea un limitador de peticiones en memoria con bloqueo temporal opcional y limpieza periódica.
func NewRateLimiter(limit int, window, blockDuration time.Duration) *RateLimiter {
	rl := &RateLimiter{
		buckets:       make(map[string]*rateBucket),
		limit:         limit,
		window:        window,
		blockDuration: blockDuration,
	}

	go rl.cleanupLoop()
	return rl
}

func (rl *RateLimiter) cleanupLoop() {
	interval := rl.window * 2
	if rl.blockDuration > interval {
		interval = rl.blockDuration
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()
		rl.mu.Lock()
		for key, b := range rl.buckets {
			if now.After(b.resetAt) && now.After(b.blockedUntil) && now.After(b.warnedUntil) {
				delete(rl.buckets, key)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Allow(key string) (allowed bool, blockedUntil time.Time, retryAfterSeconds int) {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[key]
	if !exists {
		rl.buckets[key] = &rateBucket{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, time.Time{}, 0
	}

	// Si ya está bloqueado por spam, devolver tiempo restante
	if now.Before(b.blockedUntil) {
		retry := int(b.blockedUntil.Sub(now).Seconds()) + 1
		if retry < 1 {
			retry = 1
		}
		return false, b.blockedUntil, retry
	}

	// Si la ventana expiró, reiniciar contador
	if now.After(b.resetAt) {
		b.count = 1
		b.resetAt = now.Add(rl.window)
		b.blockedUntil = time.Time{}
		return true, time.Time{}, 0
	}

	if b.count >= rl.limit {
		if rl.blockDuration > 0 {
			b.blockedUntil = now.Add(rl.blockDuration)
			retry := int(rl.blockDuration.Seconds())
			return false, b.blockedUntil, retry
		}
		retry := int(b.resetAt.Sub(now).Seconds()) + 1
		if retry < 1 {
			retry = 1
		}
		return false, b.resetAt, retry
	}

	b.count++
	return true, time.Time{}, 0
}

// AllowWithWarning aplica dos niveles progresivos contra spam:
// 1ra infracción: emite advertencia (isWarning=true) sin banear todavía y abre una ventana de gracia.
// 2da infracción dentro de la ventana de gracia: activa el bloqueo temporal (blockDuration).
func (rl *RateLimiter) AllowWithWarning(key string, warningGrace time.Duration) (allowed bool, isWarning bool, blockedUntil time.Time, retryAfterSeconds int) {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[key]
	if !exists {
		rl.buckets[key] = &rateBucket{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, false, time.Time{}, 0
	}

	// Si ya está bloqueado por spam, devolver tiempo restante
	if now.Before(b.blockedUntil) {
		retry := int(b.blockedUntil.Sub(now).Seconds()) + 1
		if retry < 1 {
			retry = 1
		}
		return false, false, b.blockedUntil, retry
	}

	// Si la ventana expiró, reiniciar contador (conservando warnedUntil si sigue vigente)
	if now.After(b.resetAt) {
		b.count = 1
		b.resetAt = now.Add(rl.window)
		b.blockedUntil = time.Time{}
		return true, false, time.Time{}, 0
	}

	if b.count >= rl.limit {
		// 1ra vez que excede el umbral (no tiene advertencia activa): advertir primero
		if now.After(b.warnedUntil) {
			b.warnedUntil = now.Add(warningGrace)
			b.count = 0
			b.resetAt = now.Add(rl.window)
			return false, true, time.Time{}, 5
		}

		// Ya fue advertido y volvió a spamear: aplicar bloqueo temporal
		b.warnedUntil = time.Time{}
		if rl.blockDuration > 0 {
			b.blockedUntil = now.Add(rl.blockDuration)
			retry := int(rl.blockDuration.Seconds())
			return false, false, b.blockedUntil, retry
		}
		retry := int(b.resetAt.Sub(now).Seconds()) + 1
		if retry < 1 {
			retry = 1
		}
		return false, false, b.resetAt, retry
	}

	b.count++
	return true, false, time.Time{}, 0
}

// RateLimitLikes protege los endpoints de toggle like contra spam en 2 pasos:
// - Permite clics normales (hasta 8 en 10s sobre un mismo post/comentario, o 35 en 10s en total).
// - 1ra infracción: devuelve 429 con nivel="advertencia" y mostrar_modal=true (sin banear).
// - 2da infracción en los siguientes 2 min: bloquea los likes por 10 minutos y devuelve 429 con nivel="bloqueo".
func RateLimitLikes() gin.HandlerFunc {
	perTargetLimiter := NewRateLimiter(8, 10*time.Second, likeSpamBlockDuration)
	globalUserLimiter := NewRateLimiter(35, 10*time.Second, likeSpamBlockDuration)

	return func(c *gin.Context) {
		actorKey := c.ClientIP()
		if val, exists := c.Get("id_usuario"); exists {
			if id, ok := val.(string); ok && id != "" {
				actorKey = id
			}
		}

		if ok, isWarning, blockedUntil, retry := globalUserLimiter.AllowWithWarning(actorKey, likeSpamWarningGrace); !ok {
			if isWarning {
				respondLikeSpamWarning(c, retry)
			} else {
				respondLikeSpamBlocked(c, blockedUntil, retry)
			}
			return
		}

		targetKey := actorKey + ":" + c.Request.URL.Path
		if ok, isWarning, blockedUntil, retry := perTargetLimiter.AllowWithWarning(targetKey, likeSpamWarningGrace); !ok {
			if isWarning {
				respondLikeSpamWarning(c, retry)
			} else {
				respondLikeSpamBlocked(c, blockedUntil, retry)
			}
			return
		}

		c.Next()
	}
}

// RateLimitMensajes protege el envío de mensajes contra ráfagas de spam (máx 20 mensajes cada 10s).
func RateLimitMensajes() gin.HandlerFunc {
	limiter := NewRateLimiter(20, 10*time.Second, 2*time.Minute)

	return func(c *gin.Context) {
		actorKey := c.ClientIP()
		if val, exists := c.Get("id_usuario"); exists {
			if id, ok := val.(string); ok && id != "" {
				actorKey = id
			}
		}

		if ok, blockedUntil, retry := limiter.Allow(actorKey); !ok {
			c.Header("Retry-After", strconv.Itoa(retry))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":           "spam_detectado",
				"mostrar_modal":   true,
				"titulo":          "Demasiados mensajes",
				"mensaje":         "Estás enviando mensajes demasiado rápido. Espera un momento antes de continuar.",
				"bloqueado_hasta": blockedUntil.Format(time.RFC3339),
				"retry_after":     retry,
			})
			return
		}

		c.Next()
	}
}

func respondLikeSpamWarning(c *gin.Context, retry int) {
	c.Header("Retry-After", strconv.Itoa(retry))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error":         "spam_advertencia",
		"nivel":         "advertencia",
		"mostrar_modal": true,
		"titulo":        "¡Ve más despacio!",
		"mensaje":       "Estás dando like demasiado rápido. Si continúas haciendo spam, tus likes se bloquearán durante 10 minutos.",
		"retry_after":   retry,
	})
}

func respondLikeSpamBlocked(c *gin.Context, blockedUntil time.Time, retry int) {
	c.Header("Retry-After", strconv.Itoa(retry))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error":           "spam_detectado",
		"nivel":           "bloqueo",
		"mostrar_modal":   true,
		"titulo":          "Demasiados intentos",
		"mensaje":         "Estás haciendo demasiado spam. No podrás dar like durante 10 minutos.",
		"bloqueado_hasta": blockedUntil.Format(time.RFC3339),
		"retry_after":     retry,
	})
}

// RateLimitAuth protege login contra ataques de fuerza bruta por IP (máx 12 intentos cada 5 min).
func RateLimitAuth() gin.HandlerFunc {
	limiter := NewRateLimiter(12, 5*time.Minute, 10*time.Minute)
	return func(c *gin.Context) {
		key := "auth:" + c.ClientIP() + ":" + c.Request.URL.Path
		if ok, blockedUntil, retry := limiter.Allow(key); !ok {
			c.Header("Retry-After", strconv.Itoa(retry))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":           "demasiados intentos de autenticación, intenta más tarde",
				"bloqueado_hasta": blockedUntil.Format(time.RFC3339),
				"retry_after":     retry,
			})
			return
		}
		c.Next()
	}
}

// RateLimitAuthCodes protege solicitud y verificación de códigos de 6 dígitos contra fuerza bruta (máx 6 intentos cada 10 min).
func RateLimitAuthCodes() gin.HandlerFunc {
	limiter := NewRateLimiter(6, 10*time.Minute, 15*time.Minute)
	return func(c *gin.Context) {
		key := "auth_code:" + c.ClientIP() + ":" + c.Request.URL.Path
		if ok, blockedUntil, retry := limiter.Allow(key); !ok {
			c.Header("Retry-After", strconv.Itoa(retry))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":           "demasiados intentos con código de verificación, espera unos minutos",
				"bloqueado_hasta": blockedUntil.Format(time.RFC3339),
				"retry_after":     retry,
			})
			return
		}
		c.Next()
	}
}
