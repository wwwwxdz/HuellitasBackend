package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"testing"
)

type mockAvistamientoRepo struct {
	repository.AvistamientoRepository
	byID          map[string]*entity.Avistamiento
	updatedEstado map[string]int
	deleted       map[string]bool
}

func (m *mockAvistamientoRepo) GetByID(_ context.Context, id string) (*entity.Avistamiento, error) {
	if a, ok := m.byID[id]; ok {
		return a, nil
	}
	return nil, errors.New("not found")
}

func (m *mockAvistamientoRepo) UpdateEstado(_ context.Context, id string, estado int) error {
	m.updatedEstado[id] = estado
	return nil
}

func (m *mockAvistamientoRepo) Delete(_ context.Context, id string) error {
	m.deleted[id] = true
	return nil
}

func TestAvistamiento_UpdateEstado_ControlDeAccesoIDOR(t *testing.T) {
	avRepo := &mockAvistamientoRepo{
		byID: map[string]*entity.Avistamiento{
			"av-1": {IDAvistamiento: "av-1", IDReporteMascota: "rep-1", IDUsuarioInformante: "user-informante"},
		},
		updatedEstado: make(map[string]int),
		deleted:       make(map[string]bool),
	}
	repRepo := &mockReporteBasicRepo{
		reportes: map[string]*entity.ReporteMascota{
			"rep-1": {IDReporteMascota: "rep-1", IDUsuario: "user-dueno"},
		},
	}

	uc := NewAvistamientoUseCase(avRepo, repRepo, nil, nil, nil)

	// Un tercero o el mismo informante NO puede aprobar su propio avistamiento
	if err := uc.UpdateEstado(context.Background(), "av-1", "user-intruso", "user", 1); !errors.Is(err, ErrAvistamientoSinPermiso) {
		t.Fatalf("esperaba ErrAvistamientoSinPermiso para intruso, got %v", err)
	}

	// El dueño del reporte SÍ puede aceptar el avistamiento
	if err := uc.UpdateEstado(context.Background(), "av-1", "user-dueno", "user", 1); err != nil {
		t.Fatalf("dueño del reporte debería poder actualizar estado, got %v", err)
	}
	if avRepo.updatedEstado["av-1"] != 1 {
		t.Fatalf("estado esperado 1, got %d", avRepo.updatedEstado["av-1"])
	}

	// Estado fuera de rango (1..3) rechazado
	if err := uc.UpdateEstado(context.Background(), "av-1", "user-dueno", "user", 99); !errors.Is(err, ErrAvistamientoEstadoInval) {
		t.Fatalf("esperaba ErrAvistamientoEstadoInval, got %v", err)
	}
}

func TestAvistamiento_Delete_ControlDeAcceso(t *testing.T) {
	avRepo := &mockAvistamientoRepo{
		byID: map[string]*entity.Avistamiento{
			"av-1": {IDAvistamiento: "av-1", IDReporteMascota: "rep-1", IDUsuarioInformante: "user-informante"},
		},
		updatedEstado: make(map[string]int),
		deleted:       make(map[string]bool),
	}
	repRepo := &mockReporteBasicRepo{
		reportes: map[string]*entity.ReporteMascota{
			"rep-1": {IDReporteMascota: "rep-1", IDUsuario: "user-dueno"},
		},
	}

	uc := NewAvistamientoUseCase(avRepo, repRepo, nil, nil, nil)

	if err := uc.Delete(context.Background(), "av-1", "user-intruso", "user"); !errors.Is(err, ErrAvistamientoSinPermiso) {
		t.Fatalf("esperaba ErrAvistamientoSinPermiso para intruso, got %v", err)
	}

	if err := uc.Delete(context.Background(), "av-1", "user-informante", "user"); err != nil {
		t.Fatalf("informante debería poder eliminar su avistamiento, got %v", err)
	}
	if !avRepo.deleted["av-1"] {
		t.Fatalf("esperaba av-1 marcado como eliminado")
	}
}
