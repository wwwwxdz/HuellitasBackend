package worker

import (
	"context"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
	"testing"
	"time"
)

type mockReporteRecordatorioRepo struct {
	repository.ReporteMascotaRepository
	candidatos []repository.ReporteRecordatorioCandidato
	marked     map[string]int
	claimOK    bool
}

func (m *mockReporteRecordatorioRepo) FindPendientesRecordatorio(_ context.Context, _ int) ([]repository.ReporteRecordatorioCandidato, error) {
	return m.candidatos, nil
}

func (m *mockReporteRecordatorioRepo) MarcarRecordatorioEnviado(_ context.Context, idReporte string, nuevoNivel int) (bool, error) {
	if !m.claimOK {
		return false, nil
	}
	m.marked[idReporte] = nuevoNivel
	return true, nil
}

type mockNotifSender struct {
	usecase.NotificacionUseCase
	sent []usecase.CrearNotificacionInput
}

func (m *mockNotifSender) CrearNotificacion(_ context.Context, in usecase.CrearNotificacionInput) error {
	m.sent = append(m.sent, in)
	return nil
}

type mockEmailSender struct {
	sentTo   []string
	sentDays []int
}

func (m *mockEmailSender) SendRecoveryCode(_, _ string) error     { return nil }
func (m *mockEmailSender) SendRegistrationCode(_, _ string) error { return nil }
func (m *mockEmailSender) SendReporteRecordatorio(to, _, _ string, _, dias int, _ string) error {
	m.sentTo = append(m.sentTo, to)
	m.sentDays = append(m.sentDays, dias)
	return nil
}

func TestReporteRecordatorioWorker_RunOnce_15y30Dias(t *testing.T) {
	now := time.Now()
	repo := &mockReporteRecordatorioRepo{
		claimOK: true,
		marked:  make(map[string]int),
		candidatos: []repository.ReporteRecordatorioCandidato{
			{
				IDReporteMascota:  "rep-15",
				IDUsuario:         "user-1",
				UsuarioNombre:     "Ana",
				UsuarioEmail:      "ana@example.com",
				NombreMascota:     "Toby",
				Estado:            entity.EstadoPerdido,
				RecordatorioNivel: 0,
				FechaReferencia:   now.Add(-16 * 24 * time.Hour),
			},
			{
				IDReporteMascota:  "rep-30",
				IDUsuario:         "user-2",
				UsuarioNombre:     "Luis",
				UsuarioEmail:      "luis@example.com",
				NombreMascota:     "Luna",
				Estado:            entity.EstadoEncontrado,
				RecordatorioNivel: 1,
				FechaReferencia:   now.Add(-32 * 24 * time.Hour),
			},
		},
	}
	notif := &mockNotifSender{}
	email := &mockEmailSender{}

	w := NewReporteRecordatorioWorker(repo, notif, email)
	enviados := w.RunOnce(context.Background())

	if enviados != 2 {
		t.Fatalf("esperaba 2 enviados, got %d", enviados)
	}
	if repo.marked["rep-15"] != 1 || repo.marked["rep-30"] != 2 {
		t.Fatalf("niveles marcados inesperados: %+v", repo.marked)
	}
	if len(notif.sent) != 2 || notif.sent[0].Tipo != entity.NotifTipoRecordatorioReporte {
		t.Fatalf("notificaciones inesperadas: %+v", notif.sent)
	}
	if !strings.Contains(notif.sent[0].Mensaje, "Toby") || !strings.Contains(notif.sent[0].Mensaje, "15 días") {
		t.Fatalf("mensaje de 15 días inesperado: %q", notif.sent[0].Mensaje)
	}
	if !strings.Contains(notif.sent[1].Mensaje, "Luna") || !strings.Contains(notif.sent[1].Mensaje, "30 días") {
		t.Fatalf("mensaje de 30 días inesperado: %q", notif.sent[1].Mensaje)
	}
	if len(email.sentTo) != 2 || email.sentDays[0] != 15 || email.sentDays[1] != 30 {
		t.Fatalf("correos inesperados: to=%+v days=%+v", email.sentTo, email.sentDays)
	}
}
