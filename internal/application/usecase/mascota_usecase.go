package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)

type ReporteMascotaUseCase interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	GetAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error)
	GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota, idUsuarioActual string, rolActual string) error
	Delete(ctx context.Context, id string, idUsuarioActual string, rolActual string) error
	GetStats(ctx context.Context) (*repository.ReportStats, error)
	GetHistorial(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error)
}

type reporteMascotaUseCase struct {
	repo          repository.ReporteMascotaRepository
	historialRepo repository.HistorialReporteMascotaRepository
}

func NewReporteMascotaUseCase(repo repository.ReporteMascotaRepository, historialRepo repository.HistorialReporteMascotaRepository) ReporteMascotaUseCase {
	return &reporteMascotaUseCase{
		repo:          repo,
		historialRepo: historialRepo,
	}
}

// geocodificarUbicacion convierte lat/long en una cadena corta legible usando Nominatim.
// Resultado esperado: "Miraflores, Lima" o "Langa, Huarochirí"
var geocodingClient = &http.Client{Timeout: 3 * time.Second}

func geocodificarUbicacion(lat, lon float64) string {
	url := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=json&lat=%f&lon=%f", lat, lon)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "HuellitasApp/1.0")
	resp, err := geocodingClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}

	var result struct {
		Address struct {
			Suburb       string `json:"suburb"`
			CityDistrict string `json:"city_district"`
			Town         string `json:"town"`
			Village      string `json:"village"`
			Municipality string `json:"municipality"`
			City         string `json:"city"`
			County       string `json:"county"`
			State        string `json:"state"`
		} `json:"address"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}

	a := result.Address

	// Zona: lo más específico disponible
	zona := a.Suburb
	if zona == "" { zona = a.CityDistrict }
	if zona == "" { zona = a.Town }
	if zona == "" { zona = a.Village }
	if zona == "" { zona = a.Municipality }

	// Ciudad/provincia: lo más cercano disponible
	ciudad := a.City
	if ciudad == "" { ciudad = a.County }
	if ciudad == "" { ciudad = a.State }

	if zona != "" && ciudad != "" {
		return zona + ", " + ciudad
	}
	if zona != "" {
		return zona
	}
	if ciudad != "" {
		return ciudad
	}
	return ""
}

func (uc *reporteMascotaUseCase) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	id := uuid.New().String()
	reporte.IDReporteMascota = id

	if reporte.Ubicacion == "" && reporte.Latitud != 0 && reporte.Longitud != 0 {
		reporte.Ubicacion = geocodificarUbicacion(reporte.Latitud, reporte.Longitud)
	}

	for i := range reporte.Imagenes {
		imgID := uuid.New().String()
		reporte.Imagenes[i].IDImagenMascota = imgID
		reporte.Imagenes[i].IDReporteMascota = id
	}

	return uc.repo.Create(ctx, reporte)
}

func (uc *reporteMascotaUseCase) GetAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error) {
	return uc.repo.FindAll(ctx, filtros)
}

func (uc *reporteMascotaUseCase) GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *reporteMascotaUseCase) Update(ctx context.Context, reporte *entity.ReporteMascota, idUsuarioActual string, rolActual string) error {
	// 1. Obtener el reporte anterior
	viejoReporte, err := uc.repo.FindByID(ctx, reporte.IDReporteMascota)
	if err != nil {
		return err
	}

	// 2. Verificar permisos: Dueño o Staff
	if rolActual != "admin" && rolActual != "moderator" && viejoReporte.IDUsuario != idUsuarioActual {
		return fmt.Errorf("no tienes permiso para editar este reporte")
	}

	// 3. Preservar el usuario original si no viene en la petición
	if reporte.IDUsuario == "" {
		reporte.IDUsuario = viejoReporte.IDUsuario
	}

	// 4. Actualizar ubicación si es necesario
	if reporte.Ubicacion == "" && reporte.Latitud != 0 && reporte.Longitud != 0 {
		reporte.Ubicacion = geocodificarUbicacion(reporte.Latitud, reporte.Longitud)
	}

	for i := range reporte.Imagenes {
		imgID := uuid.New().String()
		reporte.Imagenes[i].IDImagenMascota = imgID
		reporte.Imagenes[i].IDReporteMascota = reporte.IDReporteMascota
	}

	// 5. Guardar el reporte actualizado
	if err := uc.repo.Update(ctx, reporte); err != nil {
		return err
	}

	// 6. Registrar cambios en historial
	uc.registrarCambios(ctx, viejoReporte, reporte, idUsuarioActual)

	return nil
}

// registrarCambios guarda un snapshot completo y solo los cambios en JSONB
func (uc *reporteMascotaUseCase) registrarCambios(ctx context.Context, viejo, nuevo *entity.ReporteMascota, idUsuario string) {
	// Detectar qué cambió
	cambios := map[string]map[string]interface{}{}

	campos := []struct {
		nombre string
		viejo  interface{}
		nuevo  interface{}
	}{
		{"nombre", viejo.Nombre, nuevo.Nombre},
		{"tipo", viejo.Tipo, nuevo.Tipo},
		{"raza", viejo.Raza, nuevo.Raza},
		{"sexo", viejo.Sexo, nuevo.Sexo},
		{"tamanio", viejo.Tamanio, nuevo.Tamanio},
		{"color", viejo.Color, nuevo.Color},
		{"color_secundario", viejo.ColorSecundario, nuevo.ColorSecundario},
		{"pelo", viejo.Pelo, nuevo.Pelo},
		{"caracteristicas_especiales", viejo.CaracteristicasEspeciales, nuevo.CaracteristicasEspeciales},
		{"descripcion", viejo.Descripcion, nuevo.Descripcion},
		{"estado", viejo.Estado, nuevo.Estado},
		{"latitud", viejo.Latitud, nuevo.Latitud},
		{"longitud", viejo.Longitud, nuevo.Longitud},
		{"radio", viejo.Radio, nuevo.Radio},
		{"fecha_avistamiento", viejo.FechaAvistamiento, nuevo.FechaAvistamiento},
		{"hora_avistamiento", viejo.HoraAvistamiento, nuevo.HoraAvistamiento},
		{"ubicacion", viejo.Ubicacion, nuevo.Ubicacion},
		{"departamento", viejo.Departamento, nuevo.Departamento},
		{"provincia", viejo.Provincia, nuevo.Provincia},
		{"distrito", viejo.Distrito, nuevo.Distrito},
		{"esta_archivado", viejo.EstaArchivado, nuevo.EstaArchivado},
	}

	// Solo agregar cambios reales
	for _, c := range campos {
		if c.viejo != c.nuevo {
			cambios[c.nombre] = map[string]interface{}{
				"anterior": c.viejo,
				"nuevo":    c.nuevo,
			}
		}
	}

	// Si no hay cambios, no registrar
	if len(cambios) == 0 {
		return
	}

	// Serializar snapshot (TODO el reporte)
	snapshotJSON, _ := json.Marshal(nuevo)

	// Serializar cambios (SOLO lo modificado)
	cambiosJSON, _ := json.Marshal(cambios)

	// Crear registro de historial
	historial := &entity.HistorialReporteMascota{
		IDHistorialReporte: uuid.New().String(),
		IDReporteMascota:   nuevo.IDReporteMascota,
		Snapshot:           json.RawMessage(snapshotJSON),
		Cambios:            json.RawMessage(cambiosJSON),
		IDUsuario:          idUsuario,
		ModificadoEn:       time.Now(),
	}

	// Guardar (ignorar errores de historial)
	_ = uc.historialRepo.Create(ctx, historial)
}

func (uc *reporteMascotaUseCase) Delete(ctx context.Context, id string, idUsuarioActual string, rolActual string) error {
	reporte, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Verificar permisos: Dueño o Staff
	if rolActual != "admin" && rolActual != "moderator" && reporte.IDUsuario != idUsuarioActual {
		return fmt.Errorf("no tienes permiso para eliminar este reporte")
	}

	return uc.repo.Delete(ctx, id)
}

func (uc *reporteMascotaUseCase) GetStats(ctx context.Context) (*repository.ReportStats, error) {
	return uc.repo.GetStats(ctx)
}

func (uc *reporteMascotaUseCase) GetHistorial(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error) {
	return uc.historialRepo.GetByReporteID(ctx, idReporte, limit, offset)
}
