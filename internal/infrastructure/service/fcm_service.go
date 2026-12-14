package service

import (
	"context"
	"fmt"
	"log"
	"os"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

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

// EnviarNotificacion envia un mensaje push a un dispositivo especifico
func (s *FCMService) EnviarNotificacion(ctx context.Context, token, titulo, cuerpo string, data map[string]string) error {
	if s == nil || s.app == nil {
		return fmt.Errorf("servicio FCM no inicializado (faltan credenciales de Firebase)")
	}
	client, err := s.app.Messaging(ctx)
	if err != nil {
		return fmt.Errorf("error obteniendo cliente de mensajeria: %v", err)
	}

	// Definir el mensaje
	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: titulo,
			Body:  cuerpo,
		},
		Data: data,
		Android: &messaging.AndroidConfig{
			Priority: "high",
			Notification: &messaging.AndroidNotification{
				Sound:     "default",
				ChannelID: "high_importance_channel",
			},
		},
		APNS: &messaging.APNSConfig{
			Payload: &messaging.APNSPayload{
				Aps: &messaging.Aps{
					Sound: "default",
				},
			},
		},
	}

	// Enviar
	response, err := client.Send(ctx, message)
	if err != nil {
		return fmt.Errorf("error enviando mensaje push: %v", err)
	}

	fmt.Printf("Notificacion push enviada correctamente: %s\n", response)
	return nil
}
