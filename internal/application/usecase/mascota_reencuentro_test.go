package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
	"testing"
)

type mockReporteReencuentroRepo struct {
	repository.ReporteMascotaRepository
	reportes map[string]*entity.ReporteMascota
	saved    map[string]repository.ReencuentroDatos
}

func (m *mockReporteReencuentroRepo) FindBasicByID(_ context.Context, id string) (*entity.ReporteMascota, error) {
	if r, ok := m.reportes[id]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}

func (m *mockReporteReencuentroRepo) FindByID(_ context.Context, id string) (*entity.ReporteMascota, error) {
	if r, ok := m.reportes[id]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}

func (m *mockReporteReencuentroRepo) MarcarReunido(_ context.Context, idReporte string, datos repository.ReencuentroDatos) error {
	m.saved[idReporte] = datos
	if r, ok := m.reportes[idReporte]; ok {
		r.Estado = entity.EstadoReunido
		r.HistoriaReencuentro = datos.HistoriaReencuentro
		r.FotoReencuentro = datos.FotoReencuentro
		r.ReunidoConAyudaApp = datos.ReunidoConAyudaApp
		r.IDUsuarioAyudante = datos.IDUsuarioAyudante
	}
	return nil
}

func TestMascota_MarcarReunido_GuardaHistoriaYNotificaAyudante(t *testing.T) {
	repo := &mockReporteReencuentroRepo{
		reportes: map[string]*entity.ReporteMascota{
			"rep-1": {IDReporteMascota: "rep-1", IDUsuario: "user-dueno", Nombre: "Toby", Estado: entity.EstadoPerdido},
		},
		saved: make(map[string]repository.ReencuentroDatos),
	}
	notif := &mockNotifUC{}
	uc := NewReporteMascotaUseCase(repo, nil, nil, notif, nil, nil, nil, nil, nil)

	ayudante := "user-heroe"
	// Un tercero no puede cerrar el reporte ajeno
	_, err := uc.MarcarReunido(context.Background(), "rep-1", "user-intruso", "user", repository.ReencuentroDatos{})
	if !errors.Is(err, ErrSinPermisoReunir) {
		t.Fatalf("esperaba ErrSinPermisoReunir, got %v", err)
	}

	// El dueño cierra el caso con historia, foto y agradecimiento
	updated, err := uc.MarcarReunido(context.Background(), "rep-1", "user-dueno", "user", repository.ReencuentroDatos{
		HistoriaReencuentro: "  Lo encontramos en el parque gracias a un aviso.  ",
		FotoReencuentro:     "https://res.cloudinary.com/demo/reencuentro.jpg",
		ReunidoConAyudaApp:  true,
		IDUsuarioAyudante:   &ayudante,
	})
	if err != nil {
		t.Fatalf("error inesperado al marcar reunido: %v", err)
	}
	if updated.Estado != entity.EstadoReunido || !updated.ReunidoConAyudaApp {
		t.Fatalf("estado o flag de ayuda incorrecto: %+v", updated)
	}
	if updated.HistoriaReencuentro != "Lo encontramos en el parque gracias a un aviso." {
		t.Fatalf("historia esperada limpia, got %q", updated.HistoriaReencuentro)
	}
	if len(notif.enviadas) != 1 || notif.enviadas[0].IDUsuario != ayudante || !strings.Contains(notif.enviadas[0].Mensaje, "Toby") {
		t.Fatalf("notificación de agradecimiento inesperada: %+v", notif.enviadas)
	}
}
