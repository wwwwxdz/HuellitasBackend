package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// DBPinger permite verificar conectividad con PostgreSQL sin acoplar el handler a GORM.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// IAPinger permite verificar conectividad con el microservicio HuellitasIA.
type IAPinger interface {
	IsConfigured() bool
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db        DBPinger
	ia        IAPinger
	startedAt time.Time
}

func NewHealthHandler(db DBPinger, ia IAPinger) *HealthHandler {
	return &HealthHandler{
		db:        db,
		ia:        ia,
		startedAt: time.Now(),
	}
}

type healthCheckItem struct {
	Status    string `json:"status"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// Check godoc
// @Summary      Healthcheck del sistema
// @Description  Verifica estado de PostgreSQL y del microservicio HuellitasIA (útil para Dokploy/Docker/Render)
// @Tags         sistema
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      503  {object}  map[string]interface{}
// @Router       /health [get]
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]healthCheckItem, 2)
	overall := "ok"
	httpCode := http.StatusOK

	// 1. Verificar PostgreSQL
	dbStart := time.Now()
	if h.db == nil {
		checks["database"] = healthCheckItem{Status: "error", Detail: "no inicializada"}
		overall = "error"
		httpCode = http.StatusServiceUnavailable
	} else if err := h.db.PingContext(ctx); err != nil {
		checks["database"] = healthCheckItem{
			Status:    "error",
			LatencyMs: time.Since(dbStart).Milliseconds(),
			Detail:    "conexión fallida",
		}
		overall = "error"
		httpCode = http.StatusServiceUnavailable
	} else {
		checks["database"] = healthCheckItem{
			Status:    "ok",
			LatencyMs: time.Since(dbStart).Milliseconds(),
		}
	}

	// 2. Verificar microservicio HuellitasIA (no tumba la API principal si está degradado)
	if h.ia == nil || !h.ia.IsConfigured() {
		checks["ia_service"] = healthCheckItem{Status: "unconfigured"}
	} else {
		iaStart := time.Now()
		if err := h.ia.Ping(ctx); err != nil {
			checks["ia_service"] = healthCheckItem{
				Status:    "degraded",
				LatencyMs: time.Since(iaStart).Milliseconds(),
				Detail:    "no disponible",
			}
			if overall == "ok" {
				overall = "degraded"
			}
		} else {
			checks["ia_service"] = healthCheckItem{
				Status:    "ok",
				LatencyMs: time.Since(iaStart).Milliseconds(),
			}
		}
	}

	c.JSON(httpCode, gin.H{
		"status":         overall,
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
		"uptime_seconds": int64(time.Since(h.startedAt).Seconds()),
		"checks":         checks,
	})
}
