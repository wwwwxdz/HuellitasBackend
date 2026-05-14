package service

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// GeocodingProvider define la interfaz para servicios de mapas externos
type GeocodingProvider interface {
	Reverse(lat, lng string) (string, error)
}

type nominatimService struct {
	userAgent string
}

func NewNominatimService(userAgent string) GeocodingProvider {
	return &nominatimService{userAgent: userAgent}
}

func (s *nominatimService) Reverse(lat, lng string) (string, error) {
	client := &http.Client{}
	url := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=json&lat=%s&lon=%s&zoom=18&addressdetails=1", lat, lng)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	
	req.Header.Set("User-Agent", s.userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("geocoding provider returned status %d", resp.StatusCode)
	}

	var result struct {
		DisplayName string `json:"display_name"`
		Address     map[string]interface{} `json:"address"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	// Lógica de formateo amigable
	if road, ok := result.Address["road"].(string); ok {
		city := ""
		if c, ok := result.Address["city"].(string); ok {
			city = c
		} else if t, ok := result.Address["town"].(string); ok {
			city = t
		}
		
		if houseNum, ok := result.Address["house_number"].(string); ok {
			return fmt.Sprintf("%s %s, %s", road, houseNum, city), nil
		}
		return fmt.Sprintf("%s, %s", road, city), nil
	}

	return result.DisplayName, nil
}
