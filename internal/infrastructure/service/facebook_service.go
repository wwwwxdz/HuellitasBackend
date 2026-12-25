package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mascotas/internal/domain/entity"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

const configKeyFacebookAutoPublish = "facebook_auto_publish"

// FacebookService publica reportes automáticamente en la página de Facebook (vía Webhook Make/Zapier si FB_WEBHOOK_URL está definida, o vía Graph API directo).
type FacebookService struct {
	pageID      string
	accessToken string
	frontendURL string
	webhookURL  string
	client      *http.Client
	db          *gorm.DB
	mu          sync.RWMutex
	autoPublish bool
}

// NewFacebookService construye el publicador leyendo FB_WEBHOOK_URL, FB_PAGE_ID, FB_PAGE_ACCESS_TOKEN y FRONTEND_URL.
// La autopublicación inicia desactivada (false) por defecto salvo que en configuracion_sistema esté habilitada.
func NewFacebookService(db *gorm.DB) *FacebookService {
	frontendURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if frontendURL == "" {
		frontendURL = "https://huellitasalrescate.netlify.app"
	}

	svc := &FacebookService{
		pageID:      strings.TrimSpace(os.Getenv("FB_PAGE_ID")),
		accessToken: strings.TrimSpace(os.Getenv("FB_PAGE_ACCESS_TOKEN")),
		frontendURL: frontendURL,
		webhookURL:  strings.TrimSpace(os.Getenv("FB_WEBHOOK_URL")),
		client:      &http.Client{Timeout: 20 * time.Second},
		db:          db,
		autoPublish: false,
	}

	svc.loadAutoPublishFromDB()
	return svc
}

func (s *FacebookService) loadAutoPublishFromDB() {
	if s.db == nil {
		return
	}
	var row struct {
		ValorBool bool `gorm:"column:valor_bool"`
	}
	if err := s.db.Raw(
		"SELECT valor_bool FROM configuracion_sistema WHERE clave = ?",
		configKeyFacebookAutoPublish,
	).Scan(&row).Error; err == nil {
		s.mu.Lock()
		s.autoPublish = row.ValorBool
		s.mu.Unlock()
	}
}

// IsAutoPublishEnabled indica si la autopublicación en Facebook está activada.
func (s *FacebookService) IsAutoPublishEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.autoPublish
}

// SetAutoPublishEnabled activa o desactiva la autopublicación en Facebook y persiste el cambio en DB.
func (s *FacebookService) SetAutoPublishEnabled(ctx context.Context, enabled bool) error {
	if s.db != nil {
		err := s.db.WithContext(ctx).Exec(`
			INSERT INTO configuracion_sistema (clave, valor_bool, actualizado_en)
			VALUES (?, ?, NOW())
			ON CONFLICT (clave) DO UPDATE
			SET valor_bool = EXCLUDED.valor_bool,
			    actualizado_en = NOW()
		`, configKeyFacebookAutoPublish, enabled).Error
		if err != nil {
			return err
		}
	}

	s.mu.Lock()
	s.autoPublish = enabled
	s.mu.Unlock()
	log.Printf("[FACEBOOK] Autopublicación cambiada a: %v", enabled)
	return nil
}

// PublishReporte publica el reporte en la página de Facebook con todas sus imágenes (o solo texto si no tiene).
func (s *FacebookService) PublishReporte(ctx context.Context, reporte *entity.ReporteMascota) error {
	if reporte == nil || !s.IsAutoPublishEnabled() {
		return nil
	}

	mensaje := s.buildMensaje(reporte)
	enlace := fmt.Sprintf("%s/pets/%s", s.frontendURL, reporte.IDReporteMascota)
	caption := fmt.Sprintf("%s\n\n🔗 Ver detalles y ayudar: %s", mensaje, enlace)
	imageURLs := s.collectImageURLs(reporte.Imagenes)

	// Si está configurado un webhook (ej. Make.com / Zapier), delegamos allí para evitar restricciones de app en desarrollo.
	if s.webhookURL != "" {
		return s.publishViaWebhook(ctx, reporte, mensaje, caption, enlace, imageURLs)
	}

	if s.pageID == "" || s.accessToken == "" {
		return nil
	}

	if len(imageURLs) == 0 {
		return s.publishTextFeed(ctx, reporte.IDReporteMascota, mensaje, enlace)
	}
	return s.publishPhotoFeed(ctx, reporte.IDReporteMascota, imageURLs, caption, mensaje, enlace)
}

func (s *FacebookService) publishViaWebhook(ctx context.Context, r *entity.ReporteMascota, mensaje, caption, enlace string, imageURLs []string) error {
	imagenPrincipal := ""
	if len(imageURLs) > 0 {
		imagenPrincipal = imageURLs[0]
	}

	fotos := make([]map[string]string, 0, len(imageURLs))
	for _, u := range imageURLs {
		fotos = append(fotos, map[string]string{"url": u})
	}

	payload := map[string]interface{}{
		"id_reporte_mascota": r.IDReporteMascota,
		"estado":             r.Estado,
		"nombre":             strings.TrimSpace(r.Nombre),
		"mensaje":            mensaje,
		"caption":            caption,
		"link":               enlace,
		"imagen_principal":   imagenPrincipal,
		"imagenes":           imageURLs,
		"fotos":              fotos,
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		log.Printf("[FACEBOOK WEBHOOK] Error enviando reporte %s: %v", r.IDReporteMascota, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		errMsg := fmt.Errorf("webhook status %d: %s", resp.StatusCode, string(body))
		log.Printf("[FACEBOOK WEBHOOK] Falló reporte %s: %v", r.IDReporteMascota, errMsg)
		return errMsg
	}

	log.Printf("[FACEBOOK WEBHOOK] Reporte %s enviado correctamente (%d imágenes)", r.IDReporteMascota, len(imageURLs))
	return nil
}

func (s *FacebookService) collectImageURLs(imagenes []entity.ImagenMascota) []string {
	urls := make([]string, 0, len(imagenes))
	for _, img := range imagenes {
		if u := strings.TrimSpace(img.URL); u != "" {
			urls = append(urls, u)
		}
	}
	return urls
}

func (s *FacebookService) publishPhotoFeed(ctx context.Context, idReporte string, imageURLs []string, caption, mensaje, enlace string) error {
	mediaIDs := make([]string, 0, len(imageURLs))
	for _, imgURL := range imageURLs {
		mediaID, err := s.uploadUnpublishedPhoto(ctx, idReporte, imgURL)
		if err != nil {
			log.Printf("[FACEBOOK] Aviso: no se pudo subir imagen (%s) del reporte %s: %v", imgURL, idReporte, err)
			continue
		}
		mediaIDs = append(mediaIDs, mediaID)
	}

	if len(mediaIDs) == 0 {
		return s.publishTextFeed(ctx, idReporte, mensaje, enlace)
	}

	endpoint := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/feed", url.PathEscape(s.pageID))
	form := url.Values{}
	form.Set("access_token", s.accessToken)
	form.Set("message", caption)
	for i, mediaID := range mediaIDs {
		payload, _ := json.Marshal(map[string]string{"media_fbid": mediaID})
		form.Set(fmt.Sprintf("attached_media[%d]", i), string(payload))
	}

	if _, err := s.postForm(ctx, endpoint, form, idReporte); err != nil {
		return err
	}

	log.Printf("[FACEBOOK] Reporte %s publicado con %d imágenes en la página %s", idReporte, len(mediaIDs), s.pageID)
	return nil
}

func (s *FacebookService) uploadUnpublishedPhoto(ctx context.Context, idReporte, imageURL string) (string, error) {
	endpoint := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/photos", url.PathEscape(s.pageID))
	form := url.Values{}
	form.Set("access_token", s.accessToken)
	form.Set("url", imageURL)
	form.Set("published", "false")

	body, err := s.postForm(ctx, endpoint, form, idReporte)
	if err != nil {
		return "", err
	}

	var res struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &res); err != nil || res.ID == "" {
		return "", fmt.Errorf("respuesta inválida al subir foto sin publicar: %s", string(body))
	}
	return res.ID, nil
}

func (s *FacebookService) publishTextFeed(ctx context.Context, idReporte, mensaje, enlace string) error {
	endpoint := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/feed", url.PathEscape(s.pageID))
	form := url.Values{}
	form.Set("access_token", s.accessToken)
	form.Set("message", mensaje)
	form.Set("link", enlace)

	if _, err := s.postForm(ctx, endpoint, form, idReporte); err != nil {
		return err
	}

	log.Printf("[FACEBOOK] Reporte %s publicado (solo texto) en la página %s", idReporte, s.pageID)
	return nil
}

func (s *FacebookService) postForm(ctx context.Context, endpoint string, form url.Values, idReporte string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		log.Printf("[FACEBOOK] Error enviando publicación del reporte %s: %v", idReporte, err)
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Errorf("facebook graph api status %d: %s", resp.StatusCode, string(body))
		log.Printf("[FACEBOOK] Falló publicación del reporte %s: %v", idReporte, errMsg)
		return nil, errMsg
	}

	return body, nil
}

func (s *FacebookService) buildMensaje(r *entity.ReporteMascota) string {
	etiqueta := "🐾 REPORTE DE MASCOTA"
	switch r.Estado {
	case entity.EstadoEncontrado:
		etiqueta = "🔵 MASCOTA ENCONTRADA"
	case entity.EstadoPerdido:
		etiqueta = "🔴 MASCOTA PERDIDA"
	case entity.EstadoAvistado:
		etiqueta = "🟠 MASCOTA AVISTADA"
	case entity.EstadoAdopcion:
		etiqueta = "💚 MASCOTA EN ADOPCIÓN"
	}

	nombre := strings.TrimSpace(r.Nombre)
	if nombre == "" {
		nombre = "Sin nombre"
	}

	ubicacion := strings.TrimSpace(strings.Join(
		func() []string {
			var parts []string
			if strings.TrimSpace(r.Distrito) != "" {
				parts = append(parts, strings.TrimSpace(r.Distrito))
			} else if strings.TrimSpace(r.Direccion) != "" {
				parts = append(parts, strings.TrimSpace(r.Direccion))
			}
			if strings.TrimSpace(r.Departamento) != "" {
				parts = append(parts, strings.TrimSpace(r.Departamento))
			}
			return parts
		}(),
		", ",
	))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s: %s\n", etiqueta, nombre))
	if ubicacion != "" {
		sb.WriteString(fmt.Sprintf("📍 Zona: %s\n", ubicacion))
	}
	if (r.Recompensa != nil && *r.Recompensa) || r.MontoRecompensa > 0 {
		sb.WriteString(fmt.Sprintf("💰 Recompensa: S/. %.2f\n", r.MontoRecompensa))
	}
	if desc := strings.TrimSpace(r.Descripcion); desc != "" {
		if len(desc) > 220 {
			desc = desc[:220] + "..."
		}
		sb.WriteString(fmt.Sprintf("\n%s", desc))
	}

	return sb.String()
}
