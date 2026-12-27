package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"testing"
	"time"
)

type mockComentarioRepo struct {
	created           []*entity.ComentarioReporte
	byID              map[string]*entity.ComentarioReporte
	deleteCalled      bool
	deleteArgs        [3]string
	deleteModCalled   bool
	deleteModArgs     [2]string
}

func (m *mockComentarioRepo) Create(_ context.Context, c *entity.ComentarioReporte) error {
	c.IDComentario = "generated-comment-id"
	c.CreadoEn = time.Now()
	c.Usuario = entity.Usuario{IDUsuario: c.IDUsuario, Nombre: "Autor"}
	m.created = append(m.created, c)
	return nil
}

func (m *mockComentarioRepo) FindByReporte(_ context.Context, _, _ string, _, _ int) ([]entity.ComentarioReporte, int64, error) {
	return nil, 0, nil
}

func (m *mockComentarioRepo) FindByID(_ context.Context, id string) (*entity.ComentarioReporte, error) {
	if c, ok := m.byID[id]; ok {
		return c, nil
	}
	return nil, errors.New("not found")
}

func (m *mockComentarioRepo) Delete(_ context.Context, idReporte, idComentario, idUsuario string) error {
	m.deleteCalled = true
	m.deleteArgs = [3]string{idReporte, idComentario, idUsuario}
	return nil
}

func (m *mockComentarioRepo) DeleteByModerador(_ context.Context, _ string) error {
	return nil
}

func (m *mockComentarioRepo) DeleteByModeradorEnReporte(_ context.Context, idReporte, idComentario string) error {
	m.deleteModCalled = true
	m.deleteModArgs = [2]string{idReporte, idComentario}
	return nil
}

type mockReporteBasicRepo struct {
	repository.ReporteMascotaRepository
	reportes map[string]*entity.ReporteMascota
}

func (m *mockReporteBasicRepo) FindBasicByID(_ context.Context, id string) (*entity.ReporteMascota, error) {
	if r, ok := m.reportes[id]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}

type mockNotifUC struct {
	NotificacionUseCase
	enviadas []CrearNotificacionInput
}

func (m *mockNotifUC) CrearNotificacion(_ context.Context, in CrearNotificacionInput) error {
	m.enviadas = append(m.enviadas, in)
	return nil
}

type mockModeracionRepo struct {
	repository.ModeracionRepository
	registros []*entity.RegistroModeracion
}

func (m *mockModeracionRepo) Create(_ context.Context, r *entity.RegistroModeracion) error {
	m.registros = append(m.registros, r)
	return nil
}

func TestComentar_NotificaAlAutorDelReporte(t *testing.T) {
	cRepo := &mockComentarioRepo{}
	rRepo := &mockReporteBasicRepo{
		reportes: map[string]*entity.ReporteMascota{
			"rep-1": {IDReporteMascota: "rep-1", IDUsuario: "user-dueno", Especie: entity.Especie{Nombre: "Perro"}},
		},
	}
	nUC := &mockNotifUC{}
	uc := NewComentarioUseCase(cRepo, nUC, rRepo, nil, nil)

	c, err := uc.Comentar(context.Background(), "rep-1", "user-otro", "  ¡Lo vi por el parque!  ")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if c.Contenido != "¡Lo vi por el parque!" {
		t.Fatalf("contenido esperado limpio, got %q", c.Contenido)
	}
	if len(nUC.enviadas) != 1 {
		t.Fatalf("esperaba 1 notificación, got %d", len(nUC.enviadas))
	}
	notif := nUC.enviadas[0]
	if notif.IDUsuario != "user-dueno" || notif.IDActor != "user-otro" || notif.Tipo != entity.NotifTipoComentario {
		t.Fatalf("notificación incorrecta: %+v", notif)
	}
}

func TestResponder_RespuestaARespuesta_NotificaAlAutorDelPadre(t *testing.T) {
	raizID := "com-raiz"
	resp1ID := "com-resp-1"
	cRepo := &mockComentarioRepo{
		byID: map[string]*entity.ComentarioReporte{
			resp1ID: {
				IDComentario:      resp1ID,
				IDReporteMascota:  "rep-1",
				IDUsuario:         "user-b",
				IDComentarioPadre: &raizID,
			},
		},
	}
	rRepo := &mockReporteBasicRepo{
		reportes: map[string]*entity.ReporteMascota{
			"rep-1": {IDReporteMascota: "rep-1", IDUsuario: "user-a"},
		},
	}
	nUC := &mockNotifUC{}
	uc := NewComentarioUseCase(cRepo, nUC, rRepo, nil, nil)

	resp2, err := uc.Responder(context.Background(), resp1ID, "rep-1", "user-c", "¡Gracias por avisar!")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if resp2.IDComentarioPadre == nil || *resp2.IDComentarioPadre != resp1ID {
		t.Fatalf("id_comentario_padre esperado %q, got %v", resp1ID, resp2.IDComentarioPadre)
	}
	if len(nUC.enviadas) != 1 {
		t.Fatalf("esperaba 1 notificación, got %d", len(nUC.enviadas))
	}
	notif := nUC.enviadas[0]
	if notif.IDUsuario != "user-b" || notif.IDActor != "user-c" || notif.Tipo != entity.NotifTipoRespuesta {
		t.Fatalf("notificación de respuesta incorrecta: %+v", notif)
	}
}

func TestResponder_RechazaReporteEliminado(t *testing.T) {
	cRepo := &mockComentarioRepo{
		byID: map[string]*entity.ComentarioReporte{
			"com-1": {IDComentario: "com-1", IDReporteMascota: "rep-eliminado", IDUsuario: "user-b"},
		},
	}
	rRepo := &mockReporteBasicRepo{reportes: map[string]*entity.ReporteMascota{}}
	nUC := &mockNotifUC{}
	uc := NewComentarioUseCase(cRepo, nUC, rRepo, nil, nil)

	_, err := uc.Responder(context.Background(), "com-1", "rep-eliminado", "user-c", "hola")
	if !errors.Is(err, ErrReporteNoEncontrado) {
		t.Fatalf("esperaba ErrReporteNoEncontrado, got %v", err)
	}
}

func TestEliminar_AutorYModerador(t *testing.T) {
	cRepo := &mockComentarioRepo{}
	modRepo := &mockModeracionRepo{}
	uc := NewComentarioUseCase(cRepo, &mockNotifUC{}, &mockReporteBasicRepo{}, nil, modRepo)

	if err := uc.Eliminar(context.Background(), "rep-1", "com-1", "user-1", "user"); err != nil {
		t.Fatalf("error inesperado autor: %v", err)
	}
	if !cRepo.deleteCalled || cRepo.deleteArgs != [3]string{"rep-1", "com-1", "user-1"} {
		t.Fatalf("args Delete inesperados: %+v", cRepo.deleteArgs)
	}

	if err := uc.Eliminar(context.Background(), "rep-1", "com-2", "mod-1", "moderator"); err != nil {
		t.Fatalf("error inesperado moderador: %v", err)
	}
	if !cRepo.deleteModCalled || cRepo.deleteModArgs != [2]string{"rep-1", "com-2"} {
		t.Fatalf("args DeleteByModeradorEnReporte inesperados: %+v", cRepo.deleteModArgs)
	}
	if len(modRepo.registros) != 1 {
		t.Fatalf("esperaba 1 registro de moderación, got %d", len(modRepo.registros))
	}
}
