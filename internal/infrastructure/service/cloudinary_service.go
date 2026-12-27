package service

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

var (
	cloudinaryVersionSegmentRe = regexp.MustCompile(`(?:^|/)v\d+/`)
	cloudinaryFolderSanitizeRe = regexp.MustCompile(`[^a-zA-Z0-9/_-]`)
)

// CloudinaryUploadSignature contiene los parámetros firmados para subir directamente a Cloudinary sin exponer api_secret.
type CloudinaryUploadSignature struct {
	CloudName string `json:"cloud_name"`
	APIKey    string `json:"api_key"`
	Timestamp int64  `json:"timestamp"`
	Folder    string `json:"folder"`
	Signature string `json:"signature"`
}

// CloudinaryService gestiona operaciones administrativas en Cloudinary (ej. eliminación de imágenes).
type CloudinaryService struct {
	cloudName  string
	apiKey     string
	apiSecret  string
	httpClient *http.Client
}

// NewCloudinaryService inicializa el cliente leyendo CLOUDINARY_URL (cloudinary://key:secret@cloud_name).
func NewCloudinaryService() *CloudinaryService {
	rawURL := strings.TrimSpace(os.Getenv("CLOUDINARY_URL"))
	if rawURL == "" {
		log.Println("ADVERTENCIA: CLOUDINARY_URL no configurada; la limpieza de imágenes en Cloudinary está deshabilitada")
		return &CloudinaryService{}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "cloudinary" || parsed.Host == "" || parsed.User == nil {
		log.Printf("ADVERTENCIA: CLOUDINARY_URL inválida; limpieza de imágenes deshabilitada")
		return &CloudinaryService{}
	}

	apiKey := parsed.User.Username()
	apiSecret, hasSecret := parsed.User.Password()
	if apiKey == "" || !hasSecret || apiSecret == "" {
		log.Printf("ADVERTENCIA: CLOUDINARY_URL sin api_key o api_secret; limpieza de imágenes deshabilitada")
		return &CloudinaryService{}
	}

	return &CloudinaryService{
		cloudName:  parsed.Host,
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// IsConfigured indica si el servicio cuenta con credenciales válidas de Cloudinary.
func (s *CloudinaryService) IsConfigured() bool {
	return s != nil && s.cloudName != "" && s.apiKey != "" && s.apiSecret != ""
}

// GenerateUploadSignature genera una firma SHA-1 temporal para subidas autenticadas a Cloudinary.
func (s *CloudinaryService) GenerateUploadSignature(rawFolder string) (*CloudinaryUploadSignature, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("Cloudinary no está configurado en el servidor")
	}

	cleaned := cloudinaryFolderSanitizeRe.ReplaceAllString(strings.TrimSpace(rawFolder), "")
	cleaned = strings.Trim(cleaned, "/")
	cleaned = strings.ReplaceAll(cleaned, "..", "")
	if cleaned == "" {
		cleaned = "reportes"
	}
	if !strings.HasPrefix(cleaned, "huellitas/") {
		cleaned = "huellitas/" + cleaned
	}

	ts := time.Now().Unix()
	// Cloudinary exige parámetros ordenados alfabéticamente seguidos por api_secret
	toSign := fmt.Sprintf("folder=%s&timestamp=%d%s", cleaned, ts, s.apiSecret)
	hash := sha1.Sum([]byte(toSign))

	return &CloudinaryUploadSignature{
		CloudName: s.cloudName,
		APIKey:    s.apiKey,
		Timestamp: ts,
		Folder:    cleaned,
		Signature: hex.EncodeToString(hash[:]),
	}, nil
}

// ExtractPublicID extrae el public_id de una URL de Cloudinary perteneciente a este cloud.
func (s *CloudinaryService) ExtractPublicID(imageURL string) (string, bool) {
	if s == nil || s.cloudName == "" {
		return "", false
	}

	u, err := url.Parse(strings.TrimSpace(imageURL))
	if err != nil || !strings.Contains(strings.ToLower(u.Host), "cloudinary.com") {
		return "", false
	}

	prefix := fmt.Sprintf("/%s/", s.cloudName)
	if !strings.HasPrefix(u.Path, prefix) {
		return "", false
	}

	const uploadMarker = "/upload/"
	idx := strings.Index(u.Path, uploadMarker)
	if idx == -1 {
		return "", false
	}

	rest := u.Path[idx+len(uploadMarker):]
	if rest == "" {
		return "", false
	}

	// Si hay versión (v123456/...), todo lo previo son transformaciones; avanzamos después de la versión.
	if loc := cloudinaryVersionSegmentRe.FindStringIndex(rest); loc != nil {
		rest = rest[loc[1]:]
	}

	if rest == "" {
		return "", false
	}

	if unescaped, err := url.PathUnescape(rest); err == nil {
		rest = unescaped
	}

	ext := path.Ext(rest)
	if ext != "" {
		rest = strings.TrimSuffix(rest, ext)
	}

	rest = strings.Trim(rest, "/")
	if rest == "" {
		return "", false
	}
	return rest, true
}

// DeleteImagesByURLs elimina de Cloudinary todas las imágenes válidas en lotes de hasta 100 public_ids.
func (s *CloudinaryService) DeleteImagesByURLs(ctx context.Context, urls []string) {
	if s == nil || s.cloudName == "" || len(urls) == 0 {
		return
	}

	seen := make(map[string]struct{}, len(urls))
	publicIDs := make([]string, 0, len(urls))
	for _, raw := range urls {
		if pid, ok := s.ExtractPublicID(raw); ok {
			if _, exists := seen[pid]; !exists {
				seen[pid] = struct{}{}
				publicIDs = append(publicIDs, pid)
			}
		}
	}

	if len(publicIDs) == 0 {
		return
	}

	const batchSize = 100
	for i := 0; i < len(publicIDs); i += batchSize {
		end := i + batchSize
		if end > len(publicIDs) {
			end = len(publicIDs)
		}
		if err := s.deleteBatch(ctx, publicIDs[i:end]); err != nil {
			log.Printf("Error eliminando imágenes en Cloudinary: %v", err)
		}
	}
}

func (s *CloudinaryService) deleteBatch(ctx context.Context, publicIDs []string) error {
	params := url.Values{}
	params.Set("invalidate", "true")
	for _, pid := range publicIDs {
		params.Add("public_ids[]", pid)
	}

	endpoint := fmt.Sprintf(
		"https://api.cloudinary.com/v1_1/%s/resources/image/upload?%s",
		url.PathEscape(s.cloudName),
		params.Encode(),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(s.apiKey, s.apiSecret)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}
