package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type ReporteMascotaUseCase interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	GetAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error)
	GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota) error
	Delete(ctx context.Context, id string) error
	GetStats(ctx context.Context) (*repository.ReportStats, error)
}

type reporteMascotaUseCase struct {
	repo repository.ReporteMascotaRepository
}

func NewReporteMascotaUseCase(repo repository.ReporteMascotaRepository) ReporteMascotaUseCase {
	return &reporteMascotaUseCase{repo: repo}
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
	id, err := gonanoid.New(10)
	if err != nil {
		return err
	}
	reporte.IDReporteMascota = id

	if reporte.Ubicacion == "" && reporte.Latitud != 0 && reporte.Longitud != 0 {
		reporte.Ubicacion = geocodificarUbicacion(reporte.Latitud, reporte.Longitud)
	}

	for i := range reporte.Imagenes {
		imgID, err := gonanoid.New(10)
		if err != nil {
			return err
		}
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

func (uc *reporteMascotaUseCase) Update(ctx context.Context, reporte *entity.ReporteMascota) error {
	if reporte.Ubicacion == "" && reporte.Latitud != 0 && reporte.Longitud != 0 {
		reporte.Ubicacion = geocodificarUbicacion(reporte.Latitud, reporte.Longitud)
	}
	return uc.repo.Update(ctx, reporte)
}

func (uc *reporteMascotaUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *reporteMascotaUseCase) GetStats(ctx context.Context) (*repository.ReportStats, error) {
	return uc.repo.GetStats(ctx)
}
