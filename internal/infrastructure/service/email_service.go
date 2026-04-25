package service

import (
	"fmt"
	"log"
)

type EmailService interface {
	SendRecoveryCode(to string, code string) error
	SendRegistrationCode(to string, code string) error
}

type gmailService struct {
	// Aquí irían los campos de configuración SMTP
}

func NewEmailService() EmailService {
	return &gmailService{}
}

func (s *gmailService) SendRecoveryCode(to string, code string) error {
	// TODO: Implementar envío real con net/smtp o librería de terceros
	// Por ahora simulamos enviando a la consola
	message := fmt.Sprintf(`
--------------------------------------------------
PARA: %s
ASUNTO: Código de Recuperación - Huellitas
CUERPO:
Hola,
Tu código de seguridad para restablecer tu contraseña es: %s
Este código expirará en 10 minutos.

Si no solicitaste este cambio, ignora este mensaje.
--------------------------------------------------`, to, code)

	log.Println(message)
	return nil
}

func (s *gmailService) SendRegistrationCode(to string, code string) error {
	message := fmt.Sprintf(`
--------------------------------------------------
PARA: %s
ASUNTO: Código de Registro - Huellitas
CUERPO:
Hola,
¡Bienvenido a Huellitas! Para completar tu registro, ingresa el siguiente código: %s
Este código expirará en 10 minutos.

Si no solicitaste este código, ignora este mensaje.
--------------------------------------------------`, to, code)

	log.Println(message)
	return nil
}
