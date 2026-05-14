package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
)

type LocationHandler struct{}

func NewLocationHandler() *LocationHandler {
	return &LocationHandler{}
}

func (h *LocationHandler) ReverseGeocode(c *gin.Context) {
	lat := c.Query("lat")
	lng := c.Query("lng")
	if lng == "" {
		lng = c.Query("lon") // Soporte para ambos
	}

	if lat == "" || lng == "" {
		log.Printf("⚠️ Geocoding: faltan parámetros lat=%s, lng=%s", lat, lng)
		c.JSON(http.StatusBadRequest, gin.H{"error": "lat and lng are required"})
		return
	}

	log.Printf("🌐 Consultando dirección para: %s, %s", lat, lng)

	// Llamada a Nominatim desde el Backend
	client := &http.Client{}
	req, _ := http.NewRequest("GET", "https://nominatim.openstreetmap.org/reverse", nil)
	
	q := req.URL.Query()
	q.Add("format", "json")
	q.Add("lat", lat)
	q.Add("lon", lng)
	q.Add("zoom", "18")
	q.Add("addressdetails", "1")
	req.URL.RawQuery = q.Encode()

	// Nominatim requiere User-Agent identificable
	req.Header.Set("User-Agent", "HuellitasApp/1.0 (contacto: admin@huellitas.com)")

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ Error llamando a Nominatim: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to contact geocoding service"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Printf("❌ Nominatim devolvió status: %d", resp.StatusCode)
		c.JSON(http.StatusBadGateway, gin.H{"error": "external geocoding service error"})
		return
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse geocoding response"})
		return
	}

	// Extraemos la dirección amigable
	address, ok := result["address"].(map[string]interface{})
	displayName := ""
	if ok {
		road, _ := address["road"].(string)
		houseNumber, _ := address["house_number"].(string)
		city, _ := address["city"].(string)
		if city == "" {
			city, _ = address["town"].(string)
		}
		if city == "" {
			city, _ = address["village"].(string)
		}

		if road != "" {
			if houseNumber != "" {
				displayName = road + " " + houseNumber + ", " + city
			} else {
				displayName = road + ", " + city
			}
		}
	}

	if displayName == "" {
		displayName, _ = result["display_name"].(string)
	}

	log.Printf("✅ Dirección encontrada: %s", displayName)

	c.JSON(http.StatusOK, gin.H{
		"address": displayName,
		"raw":     result,
	})
}
