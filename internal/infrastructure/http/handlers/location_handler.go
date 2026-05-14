package handlers

import (
	"log"
	"net/http"
	"mascotas/internal/application/usecase"
	"github.com/gin-gonic/gin"
)

type LocationHandler struct {
	locationUC usecase.LocationUseCase
}

func NewLocationHandler(luc usecase.LocationUseCase) *LocationHandler {
	return &LocationHandler{locationUC: luc}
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
