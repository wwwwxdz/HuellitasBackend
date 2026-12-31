package handlers

import (
	"log"
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type LocationHandler struct {
	locationUC usecase.LocationUseCase
}

func NewLocationHandler(luc usecase.LocationUseCase) *LocationHandler {
	return &LocationHandler{locationUC: luc}
}

func extractClientIP(c *gin.Context) string {
	if cfIP := strings.TrimSpace(c.GetHeader("CF-Connecting-IP")); cfIP != "" {
		return cfIP
	}
	if xff := strings.TrimSpace(c.GetHeader("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := strings.TrimSpace(c.GetHeader("X-Real-IP")); xri != "" {
		return xri
	}
	return c.ClientIP()
}

func (h *LocationHandler) ReverseGeocode(c *gin.Context) {
	lat := c.Query("lat")
	lng := c.Query("lng")
	if lng == "" {
		lng = c.Query("lon")
	}

	if lat == "" || lng == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lat and lng are required"})
		return
	}

	address, err := h.locationUC.GetAddressFromCoords(lat, lng)
	if err != nil {
		log.Printf("❌ Error en UseCase Location: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get address"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"address": address,
	})
}

// GetLocationByIP godoc
// @Summary      Detectar ubicación por IP
// @Description  Resuelve departamento, ciudad y coordenadas aproximadas a partir de la IP del visitante (con caché en memoria)
// @Tags         location
// @Produce      json
// @Success      200  {object}  service.IPGeoResult
// @Router       /api/v1/location/ip [get]
func (h *LocationHandler) GetLocationByIP(c *gin.Context) {
	ip := extractClientIP(c)
	result, err := h.locationUC.GetLocationByIP(c.Request.Context(), ip)
	if err != nil || result == nil {
		c.JSON(http.StatusOK, service.IPGeoResult{Detected: false})
		return
	}
	c.JSON(http.StatusOK, result)
}
