package service

import "context"

// PushMessage representa el payload agnóstico de una notificación push.
type PushMessage struct {
	Titulo    string
	Cuerpo    string
	Prioridad string // "high" | "normal"
	Data      map[string]string
}

// PushNotificationService define el contrato para envío de notificaciones push (DIP).
type PushNotificationService interface {
	EnviarNotificacion(ctx context.Context, token string, msg PushMessage) (invalidToken bool, err error)
	EnviarMulticast(ctx context.Context, tokens []string, msg PushMessage) (invalidTokens []string, err error)
}
