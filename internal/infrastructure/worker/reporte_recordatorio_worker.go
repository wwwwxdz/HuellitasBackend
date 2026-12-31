package worker

import (
	"context"
	"fmt"
	"log"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/service"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultReminderInterval = 6 * time.Hour
	defaultInitialDelay     = 2 * time.Minute
	defaultBatchLimit       = 50
	reminderDaysNivel1      = 15
	reminderDaysNivel2      = 30
)

// ReporteRecordatorioWorker revisa periódicamente reportes abiertos de 15 y 30 días
// y notifica a sus autores por notificación in-app/push + correo electrónico.
type ReporteRecordatorioWorker struct {
	reporteRepo  repository.ReporteMascotaRepository
	notifUC      usecase.NotificacionUseCase
	emailService service.EmailService
	frontendURL  string
	interval     time.Duration
	initialDelay time.Duration
	batchLimit   int
}

func NewReporteRecordatorioWorker(
	reporteRepo repository.ReporteMascotaRepository,
	notifUC usecase.NotificacionUseCase,
	emailService service.EmailService,
) *ReporteRecordatorioWorker {
	interval := defaultReminderInterval
	if raw := strings.TrimSpace(os.Getenv("RECORDATORIO_INTERVAL_HOURS")); raw != "" {
		if h, err := strconv.Atoi(raw); err == nil && h > 0 {
			interval = time.Duration(h) * time.Hour
		}
	}

	frontendURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if frontendURL == "" {
		frontendURL = "https://huellitasalrescate.netlify.app"
	}

	return &ReporteRecordatorioWorker{
		reporteRepo:  reporteRepo,
		notifUC:      notifUC,
		emailService: emailService,
		frontendURL:  frontendURL,
		interval:     interval,
		initialDelay: defaultInitialDelay,
		batchLimit:   defaultBatchLimit,
	}
}

// Start inicia el bucle periódico del worker hasta que ctx sea cancelado.
func (w *ReporteRecordatorioWorker) Start(ctx context.Context) {
	log.Printf("[CRON-RECORDATORIO] Worker iniciado (intervalo=%s, lote=%d)", w.interval, w.batchLimit)

	// Esperar un poco al arrancar para no competir con el startup de la API
	timer := time.NewTimer(w.initialDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return
	case <-timer.C:
		w.RunOnce(ctx)
	}

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[CRON-RECORDATORIO] Worker detenido")
			return
		case <-ticker.C:
			w.RunOnce(ctx)
		}
	}
}

// RunOnce ejecuta una pasada completa sobre un lote de reportes candidatos.
func (w *ReporteRecordatorioWorker) RunOnce(parentCtx context.Context) int {
	ctx, cancel := context.WithTimeout(parentCtx, 2*time.Minute)
	defer cancel()

	candidatos, err := w.reporteRepo.FindPendientesRecordatorio(ctx, w.batchLimit)
	if err != nil {
		log.Printf("[CRON-RECORDATORIO] Error consultando reportes pendientes: %v", err)
		return 0
	}
	if len(candidatos) == 0 {
		return 0
	}

	enviados := 0
	now := time.Now()
	for _, c := range candidatos {
		targetNivel, dias := resolveReminderTarget(now, c.FechaReferencia, c.RecordatorioNivel)
		if targetNivel == 0 {
			continue
		}

		// Bloqueo optimista en BD: evita duplicados si hay varias réplicas o reinicios
		claimed, err := w.reporteRepo.MarcarRecordatorioEnviado(ctx, c.IDReporteMascota, targetNivel)
		if err != nil {
			log.Printf("[CRON-RECORDATORIO] Error marcando reporte %s: %v", c.IDReporteMascota, err)
			continue
		}
		if !claimed {
			continue
		}

		mensaje := buildReminderMessage(c.NombreMascota, c.Estado, dias)

		if w.notifUC != nil {
			if err := w.notifUC.CrearNotificacion(ctx, usecase.CrearNotificacionInput{
				IDUsuario:   c.IDUsuario,
				Tipo:        entity.NotifTipoRecordatorioReporte,
				Mensaje:     mensaje,
				EntidadTipo: entity.NotifEntidadReporte,
				IDEntidad:   c.IDReporteMascota,
			}); err != nil {
				log.Printf("[CRON-RECORDATORIO] Error enviando notificación a %s: %v", c.IDUsuario, err)
			}
		}

		if w.emailService != nil && strings.TrimSpace(c.UsuarioEmail) != "" {
			reporteURL := fmt.Sprintf("%s/pets/%s", w.frontendURL, c.IDReporteMascota)
			if err := w.emailService.SendReporteRecordatorio(
				c.UsuarioEmail,
				c.UsuarioNombre,
				c.NombreMascota,
				c.Estado,
				dias,
				reporteURL,
			); err != nil {
				log.Printf("[CRON-RECORDATORIO] Error enviando correo a %s: %v", c.UsuarioEmail, err)
			}
		}

		enviados++
	}

	if enviados > 0 {
		log.Printf("[CRON-RECORDATORIO] Enviados %d recordatorios de reportes antiguos", enviados)
	}
	return enviados
}

func resolveReminderTarget(now, fechaRef time.Time, nivelActual int) (nuevoNivel int, dias int) {
	elapsedDays := int(now.Sub(fechaRef).Hours() / 24)
	if elapsedDays >= reminderDaysNivel2 && nivelActual < 2 {
		return 2, reminderDaysNivel2
	}
	if elapsedDays >= reminderDaysNivel1 && nivelActual < 1 {
		return 1, reminderDaysNivel1
	}
	return 0, 0
}

func buildReminderMessage(nombreMascota string, estado, dias int) string {
	nombre := strings.TrimSpace(nombreMascota)
	if nombre == "" {
		nombre = "tu mascota"
	}

	switch estado {
	case entity.EstadoEncontrado:
		return fmt.Sprintf("¿Ya ubicaste a la familia de %s? Han pasado %d días. Actualiza su estado si ya fue reunido.", nombre, dias)
	case entity.EstadoAvistado:
		return fmt.Sprintf("Tu reporte de avistamiento de %s lleva %d días abierto. Actualiza su estado si hay novedades.", nombre, dias)
	default:
		return fmt.Sprintf("¿Ya encontraste a %s? Han pasado %d días. Actualiza su estado para mantener el mapa al día.", nombre, dias)
	}
}
