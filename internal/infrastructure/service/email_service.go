package service

import (
	"fmt"
	"log"
	"os"

	"github.com/resend/resend-go/v3"
)

type EmailService interface {
	SendRecoveryCode(to string, code string) error
	SendRegistrationCode(to string, code string) error
}

type resendService struct {
	apiKey string
	from   string
	client *resend.Client
}

func NewEmailService() EmailService {
	apiKey := os.Getenv("RESEND_API_KEY")
	from := os.Getenv("RESEND_FROM")
	if from == "" {
		from = "onboarding@resend.dev"
	}

	var client *resend.Client
	if apiKey != "" {
		client = resend.NewClient(apiKey)
	}

	return &resendService{
		apiKey: apiKey,
		from:   from,
		client: client,
	}
}

func (s *resendService) sendMail(to string, subject string, htmlBody string, textBody string) error {
	// Fallback si no está configurada la API key (Modo Simulación)
	if s.apiKey == "" || s.client == nil {
		log.Printf(`
-----------------[ MODO SIMULACIÓN SMTP/RESEND ]-----------------
PARA: %s
ASUNTO: %s
CUERPO:
%s
-----------------------------------------------------------------`, to, subject, textBody)
		return nil
	}

	// Advertencia por la restricción de onboarding@resend.dev de Resend
	if s.from == "onboarding@resend.dev" {
		log.Printf("[RESEND] Alerta: Usando 'onboarding@resend.dev'. Resend solo enviará el correo con éxito si el destinatario es tu propia cuenta registrada de Resend (ej. guillejesusxd@gmail.com). Para otros destinatarios, debes verificar tu propio dominio.")
	}

	params := &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
	}

	sent, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("[RESEND] Error enviando correo a %s: %v", to, err)
		return err
	}

	log.Printf("[RESEND] Correo enviado exitosamente a %s. ID: %s", to, sent.Id)
	return nil
}

func (s *resendService) SendRecoveryCode(to string, code string) error {
	subject := "Código de Recuperación - Huellitas"
	htmlBody := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px; border: 1px solid #e2e8f0; border-radius: 8px;">
			<h2 style="color: #6366f1; text-align: center;">Recuperación de Contraseña</h2>
			<p>Hola,</p>
			<p>Has solicitado restablecer tu contraseña en <strong>Huellitas</strong>. Utiliza el siguiente código de seguridad para continuar:</p>
			<div style="text-align: center; margin: 30px 0;">
				<span style="font-size: 32px; font-weight: bold; letter-spacing: 4px; color: #1e1b4b; background-color: #f1f5f9; padding: 12px 24px; border-radius: 6px; border: 1px dashed #cbd5e1;">%s</span>
			</div>
			<p style="color: #64748b; font-size: 14px;">Este código expirará en 10 minutos por razones de seguridad.</p>
			<p style="color: #64748b; font-size: 14px;">Si no solicitaste este cambio, por favor ignora este correo electrónico.</p>
			<hr style="border: 0; border-top: 1px solid #e2e8f0; margin: 20px 0;">
			<p style="font-size: 12px; color: #94a3b8; text-align: center;">&copy; 2026 Huellitas. Todos los derechos reservados.</p>
		</div>
	`, code)
	textBody := fmt.Sprintf("Hola,\n\nTu código de seguridad para restablecer tu contraseña en Huellitas es: %s\n\nEste código expirará en 10 minutos.\n\nSi no solicitaste este cambio, por favor ignora este correo.", code)
	return s.sendMail(to, subject, htmlBody, textBody)
}

func (s *resendService) SendRegistrationCode(to string, code string) error {
	subject := "Código de Registro - Huellitas"
	htmlBody := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px; border: 1px solid #e2e8f0; border-radius: 8px;">
			<h2 style="color: #6366f1; text-align: center;">¡Bienvenido a Huellitas!</h2>
			<p>Hola,</p>
			<p>Para completar tu registro y unirte a nuestra comunidad, ingresa el siguiente código en la aplicación móvil:</p>
			<div style="text-align: center; margin: 30px 0;">
				<span style="font-size: 32px; font-weight: bold; letter-spacing: 4px; color: #1e1b4b; background-color: #f1f5f9; padding: 12px 24px; border-radius: 6px; border: 1px dashed #cbd5e1;">%s</span>
			</div>
			<p style="color: #64748b; font-size: 14px;">Este código expirará en 10 minutos por razones de seguridad.</p>
			<p style="color: #64748b; font-size: 14px;">Si no iniciaste este registro, por favor ignora este correo electrónico.</p>
			<hr style="border: 0; border-top: 1px solid #e2e8f0; margin: 20px 0;">
			<p style="font-size: 12px; color: #94a3b8; text-align: center;">&copy; 2026 Huellitas. Todos los derechos reservados.</p>
		</div>
	`, code)
	textBody := fmt.Sprintf("Hola,\n\n¡Bienvenido a Huellitas! Para completar tu registro, ingresa el siguiente código en la aplicación: %s\n\nEste código expirará en 10 minutos.\n\nSi no solicitaste este código, por favor ignora este correo.", code)
	return s.sendMail(to, subject, htmlBody, textBody)
}
