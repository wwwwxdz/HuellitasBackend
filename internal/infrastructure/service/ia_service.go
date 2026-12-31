package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// IAEmbedResult representa la respuesta de POST /embed de HuellitasIA.
type IAEmbedResult struct {
	Embedding          []float32 `json:"embedding"`
	Dimension          int       `json:"dimension"`
	Model              string    `json:"model"`
	ElapsedMs          int64     `json:"elapsed_ms"`
	Cropped            bool      `json:"cropped"`
	TTA                bool      `json:"tta"`
	DetectedLabel      *string   `json:"detected_label,omitempty"`
	DetectedConfidence *float32  `json:"detected_confidence,omitempty"`
}

// IARerankCandidate representa un candidato enviado a Etapa 2 (POST /rerank).
type IARerankCandidate struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Image       string  `json:"image"`
	VectorScore float32 `json:"vector_score"`
}

// IARerankItem representa el veredicto del VLM para un candidato.
type IARerankItem struct {
	ID          string   `json:"id"`
	Probability float32  `json:"probability"`
	FaceMatch   *float32 `json:"face_match,omitempty"`
	CoatMatch   *float32 `json:"coat_match,omitempty"`
	Verdict     string   `json:"verdict"`
	Reason      string   `json:"reason"`
}

// IARerankResult representa la respuesta de POST /rerank de HuellitasIA.
type IARerankResult struct {
	Model     string         `json:"model"`
	ElapsedMs int64          `json:"elapsed_ms"`
	Results   []IARerankItem `json:"results"`
}

// IAService es el cliente HTTP interno hacia el microservicio HuellitasIA (Rust).
type IAService struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewIAService construye el cliente leyendo IA_SERVICE_URL e IA_API_KEY del entorno.
func NewIAService() *IAService {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("IA_SERVICE_URL")), "/")
	apiKey := strings.TrimSpace(os.Getenv("IA_API_KEY"))

	return &IAService{
		baseURL: baseURL,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: 45 * time.Second},
	}
}

// IsConfigured indica si el microservicio HuellitasIA está configurado.
func (s *IAService) IsConfigured() bool {
	return s != nil && s.baseURL != "" && s.apiKey != ""
}

// Ping verifica la salud del microservicio HuellitasIA (GET /health) con timeout corto.
func (s *IAService) Ping(ctx context.Context) error {
	if !s.IsConfigured() {
		return fmt.Errorf("unconfigured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	if s.apiKey != "" {
		req.Header.Set("X-API-Key", s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func (s *IAService) embedEndpoint(modelo string) string {
	ep := s.baseURL + "/embed"
	if m := strings.TrimSpace(modelo); m != "" {
		ep += "?model=" + url.QueryEscape(m)
	}
	return ep
}

// EmbedURL solicita el embedding vectorial enviando una URL (ej. Cloudinary).
func (s *IAService) EmbedURL(ctx context.Context, imageURL string, modelo string) (*IAEmbedResult, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("servicio de IA no configurado (define IA_SERVICE_URL e IA_API_KEY)")
	}

	bodyBytes, err := json.Marshal(map[string]string{"image_url": strings.TrimSpace(imageURL)})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.embedEndpoint(modelo), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", s.apiKey)

	return s.doEmbedRequest(req)
}

// EmbedBytes solicita el embedding vectorial subiendo directamente los bytes de una imagen.
func (s *IAService) EmbedBytes(ctx context.Context, filename string, data []byte, modelo string) (*IAEmbedResult, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("servicio de IA no configurado (define IA_SERVICE_URL e IA_API_KEY)")
	}
	if filename == "" {
		filename = "query.jpg"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("image", filename)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.embedEndpoint(modelo), &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-API-Key", s.apiKey)

	return s.doEmbedRequest(req)
}

// RerankTop ejecuta la Etapa 2 (Juez Visual VLM) sobre el Top N candidatos (máx 5).
func (s *IAService) RerankTop(ctx context.Context, queryImage string, candidates []IARerankCandidate) (*IARerankResult, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("servicio de IA no configurado")
	}

	payload := map[string]any{
		"query_image": queryImage,
		"candidates":  candidates,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/rerank", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error conectando con HuellitasIA /rerank: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HuellitasIA /rerank respondió %d: %s", resp.StatusCode, string(respBytes))
	}

	var result IARerankResult
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("respuesta inválida de HuellitasIA /rerank: %w", err)
	}
	return &result, nil
}

func (s *IAService) doEmbedRequest(req *http.Request) (*IAEmbedResult, error) {
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error conectando con HuellitasIA /embed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HuellitasIA /embed respondió %d: %s", resp.StatusCode, string(respBytes))
	}

	var result IAEmbedResult
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("respuesta inválida de HuellitasIA /embed: %w", err)
	}
	return &result, nil
}
