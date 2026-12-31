package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// IPGeoResult representa la ubicación aproximada resuelta a partir de la IP del cliente.
type IPGeoResult struct {
	CountryCode  string  `json:"country_code"`
	Country      string  `json:"country"`
	Departamento string  `json:"departamento"`
	Ciudad       string  `json:"ciudad"`
	Lat          float64 `json:"lat"`
	Lng          float64 `json:"lng"`
	Detected     bool    `json:"detected"`
}

// IPGeoProvider define el contrato para geolocalización por IP.
type IPGeoProvider interface {
	LookupIP(ctx context.Context, ip string) (*IPGeoResult, error)
}

type ipGeoCacheEntry struct {
	result    *IPGeoResult
	expiresAt time.Time
}

type ipGeoService struct {
	client *http.Client
	mu     sync.RWMutex
	cache  map[string]ipGeoCacheEntry
	ttl    time.Duration
}

const (
	ipGeoCacheTTL      = 30 * time.Minute
	ipGeoMaxCacheItems = 5000
	ipGeoHTTPTimeout   = 3 * time.Second
)

// NewIPGeoService crea un cliente de geolocalización por IP con caché en memoria y fallback automático.
func NewIPGeoService() IPGeoProvider {
	s := &ipGeoService{
		client: &http.Client{Timeout: ipGeoHTTPTimeout},
		cache:  make(map[string]ipGeoCacheEntry),
		ttl:    ipGeoCacheTTL,
	}
	go s.cleanupLoop()
	return s
}

func (s *ipGeoService) cleanupLoop() {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		s.mu.Lock()
		for k, entry := range s.cache {
			if now.After(entry.expiresAt) {
				delete(s.cache, k)
			}
		}
		s.mu.Unlock()
	}
}

func isPrivateOrLocalIP(raw string) bool {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return true
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func normalizePeruPlaceName(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	lower := strings.ToLower(cleaned)
	replacements := map[string]string{
		"lima province":                   "Lima",
		"lima region":                     "Lima",
		"departamento de lima":            "Lima",
		"lima metropolitana":              "Lima",
		"constitutional province of callao": "Callao",
		"ancash":                          "Ancash",
		"áncash":                          "Ancash",
		"la libertad":                     "La Libertad",
		"arequipa":                        "Arequipa",
		"cusco":                           "Cusco",
		"cuzco":                           "Cusco",
		"piura":                           "Piura",
	}
	if mapped, ok := replacements[lower]; ok {
		return mapped
	}
	// Quitar prefijos comunes devueltos por algunos proveedores ("Departamento de ...", "Región ...")
	for _, prefix := range []string{"departamento de ", "region de ", "región de ", "provincia de "} {
		if strings.HasPrefix(lower, prefix) {
			return strings.TrimSpace(cleaned[len(prefix):])
		}
	}
	return cleaned
}

func (s *ipGeoService) LookupIP(ctx context.Context, ip string) (*IPGeoResult, error) {
	queryIP := strings.TrimSpace(ip)
	cacheKey := queryIP
	if isPrivateOrLocalIP(queryIP) {
		queryIP = ""
		cacheKey = "__self__"
	}

	now := time.Now()
	s.mu.RLock()
	if entry, ok := s.cache[cacheKey]; ok && now.Before(entry.expiresAt) {
		resCopy := *entry.result
		s.mu.RUnlock()
		return &resCopy, nil
	}
	s.mu.RUnlock()

	res, err := s.fetchFromIPAPI(ctx, queryIP)
	if err != nil || res == nil || !res.Detected {
		res, err = s.fetchFromIPWhois(ctx, queryIP)
	}
	if err != nil || res == nil {
		return &IPGeoResult{Detected: false}, err
	}

	res.Departamento = normalizePeruPlaceName(res.Departamento)
	res.Ciudad = normalizePeruPlaceName(res.Ciudad)

	s.mu.Lock()
	if len(s.cache) >= ipGeoMaxCacheItems {
		s.cache = make(map[string]ipGeoCacheEntry)
	}
	s.cache[cacheKey] = ipGeoCacheEntry{
		result:    res,
		expiresAt: now.Add(s.ttl),
	}
	s.mu.Unlock()

	resCopy := *res
	return &resCopy, nil
}

func (s *ipGeoService) fetchFromIPAPI(ctx context.Context, ip string) (*IPGeoResult, error) {
	endpoint := "http://ip-api.com/json/?fields=status,country,countryCode,regionName,city,lat,lon&lang=es"
	if ip != "" {
		endpoint = fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,countryCode,regionName,city,lat,lon&lang=es", ip)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ip-api status %d", resp.StatusCode)
	}

	var data struct {
		Status      string  `json:"status"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		RegionName  string  `json:"regionName"`
		City        string  `json:"city"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if data.Status != "success" {
		return nil, fmt.Errorf("ip-api lookup failed")
	}

	return &IPGeoResult{
		CountryCode:  data.CountryCode,
		Country:      data.Country,
		Departamento: data.RegionName,
		Ciudad:       data.City,
		Lat:          data.Lat,
		Lng:          data.Lon,
		Detected:     true,
	}, nil
}

func (s *ipGeoService) fetchFromIPWhois(ctx context.Context, ip string) (*IPGeoResult, error) {
	endpoint := "https://ipwho.is/"
	if ip != "" {
		endpoint = fmt.Sprintf("https://ipwho.is/%s", ip)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ipwho.is status %d", resp.StatusCode)
	}

	var data struct {
		Success     bool    `json:"success"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Region      string  `json:"region"`
		City        string  `json:"city"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if !data.Success {
		return nil, fmt.Errorf("ipwho.is lookup failed")
	}

	return &IPGeoResult{
		CountryCode:  data.CountryCode,
		Country:      data.Country,
		Departamento: data.Region,
		Ciudad:       data.City,
		Lat:          data.Latitude,
		Lng:          data.Longitude,
		Detected:     true,
	}, nil
}
