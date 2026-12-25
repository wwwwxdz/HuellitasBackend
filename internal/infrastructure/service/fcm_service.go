package service

import (
	"context"
	"fmt"
	"log"
	domainService "mascotas/internal/domain/service"
	"os"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

const fcmMulticastBatchSize = 500

type FCMService struct {
	app *firebase.App
}

func NewFCMService(credentialsPath string) *FCMService {
	var opt option.ClientOption

	if rawJSON := os.Getenv("FIREBASE_CREDENTIALS_JSON"); rawJSON != "" {
		opt = option.WithCredentialsJSON([]byte(rawJSON))
	} else {
		candidates := []string{
			os.Getenv("FIREBASE_CREDENTIALS_PATH"),
			"/etc/secrets/firebase-service-account.json",
			credentialsPath,
		}
		var found string
		for _, p := range candidates {
			if p == "" {
				continue
			}
			if _, err := os.Stat(p); err == nil {
				found = p
				break
			}
		}
		if found == "" {
			log.Printf("ADVERTENCIA: credenciales de Firebase no encontradas; notificaciones push deshabilitadas")
			return &FCMService{}
		}
		opt = option.WithCredentialsFile(found)
	}

	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("error initializing firebase app: %v", err)
	}

	return &FCMService{app: app}
}

func buildAndroidConfig(prioridad string) *messaging.AndroidConfig {
	p := "normal"
	channelID := "default_channel"
	if prioridad == "high" {
		p = "high"
		channelID = "high_importance_channel"
	}
	return &messaging.AndroidConfig{
		Priority: p,
		Notification: &messaging.AndroidNotification{
			Sound:     "default",
			ChannelID: channelID,
		},
	}
}

func buildAPNSConfig() *messaging.APNSConfig {
	return &messaging.APNSConfig{
		Payload: &messaging.APNSPayload{
			Aps: &messaging.Aps{
				Sound: "default",
			},
		},
	}
}

func isInvalidFCMTokenError(err error) bool {
	if err == nil {
		return false
	}
	return messaging.IsUnregistered(err) || messaging.IsSenderIDMismatch(err)
}

// EnviarNotificacion envía un mensaje push a un dispositivo específico e indica si el token expiró.
func (s *FCMService) EnviarNotificacion(ctx context.Context, token string, msg domainService.PushMessage) (bool, error) {
	if s == nil || s.app == nil || token == "" {
		return false, nil
	}

	client, err := s.app.Messaging(ctx)
	if err != nil {
		return false, fmt.Errorf("error obteniendo cliente de mensajeria: %w", err)
	}

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: msg.Titulo,
			Body:  msg.Cuerpo,
		},
		Data:    msg.Data,
		Android: buildAndroidConfig(msg.Prioridad),
		APNS:    buildAPNSConfig(),
	}

	if _, err := client.Send(ctx, message); err != nil {
		return isInvalidFCMTokenError(err), fmt.Errorf("error enviando mensaje push: %w", err)
	}

	return false, nil
}

// EnviarMulticast envía push en lotes de hasta 500 tokens usando SendEachForMulticast
// y devuelve los tokens que Firebase reportó como no registrados/inválidos para limpiarlos.
func (s *FCMService) EnviarMulticast(ctx context.Context, tokens []string, msg domainService.PushMessage) ([]string, error) {
	if s == nil || s.app == nil || len(tokens) == 0 {
		return nil, nil
	}

	client, err := s.app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo cliente de mensajeria: %w", err)
	}

	androidCfg := buildAndroidConfig(msg.Prioridad)
	apnsCfg := buildAPNSConfig()
	notif := &messaging.Notification{
		Title: msg.Titulo,
		Body:  msg.Cuerpo,
	}

	var invalidTokens []string
	var lastErr error

	for start := 0; start < len(tokens); start += fcmMulticastBatchSize {
		end := start + fcmMulticastBatchSize
		if end > len(tokens) {
			end = len(tokens)
		}
		chunk := tokens[start:end]

		batchResp, err := client.SendEachForMulticast(ctx, &messaging.MulticastMessage{
			Tokens:       chunk,
			Notification: notif,
			Data:         msg.Data,
			Android:      androidCfg,
			APNS:         apnsCfg,
		})
		if err != nil {
			lastErr = err
			continue
		}

		for i, resp := range batchResp.Responses {
			if !resp.Success && isInvalidFCMTokenError(resp.Error) {
				invalidTokens = append(invalidTokens, chunk[i])
			}
		}
	}

	return invalidTokens, lastErr
}
