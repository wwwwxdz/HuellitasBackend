package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

type ReporteFiltros struct {
	Search          string  // busca en nombre
	Estado          int     // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion (0=todos)
	Ubicacion       string  // busca en ubicacion
	Departamento    string  // busca en departamento
	Provincia       string  // busca en provincia
	Distrito        string  // busca en distrito
	IDEspecie       string  // id de la especie
	IDRaza          string  // id de la raza
	IDUsuario       string  // filtrar por usuario creador
	IDUsuarioActual string  // para saber si el usuario actual dio like
	IDUsuarioLike   string  // filtrar por usuario que dio like
	StartDate       string  // YYYY-MM-DD
	EndDate         string  // YYYY-MM-DD
	Latitud         float64 // Centro de búsqueda: Latitud
	Longitud        float64 // Centro de búsqueda: Longitud
	Radio           float64 // Radio en kilómetros
	OrderBy         string  // 'desc' = más recientes (default), 'asc' = más antiguos
	Page            int     // página (default 1)
	Limit           int     // cantidad por página (default 12)
}

type ReportStats struct {
	Total       int64
	Perdidos    int64
	Encontrados int64
	Avistados   int64
	Reunidos    int64
	Adopciones  int64
}

type AdminDashboardStats struct {
	TotalUsuarios      int64
	UsuariosActivos24h int64
	TotalReportes      int64
	ReportesHoy        int64
	MascotasReunidas   int64
	EspeciesPopulares  map[string]int64
	ReportesPorEstado  map[string]int64
}

type ReporteMascotaRepository interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	FindAll(ctx context.Context, filtros ReporteFiltros) ([]entity.ReporteMascota, int64, error)
	FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	GetStats(ctx context.Context) (*ReportStats, error)
	GetDashboardStats(ctx context.Context) (*AdminDashboardStats, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota) error
	Delete(ctx context.Context, id string) error
	DeleteBulk(ctx context.Context, ids []string) error
	IncrementarComentarios(ctx context.Context, id string) error
	DecrementarComentarios(ctx context.Context, id string) error
	IncrementarLikes(ctx context.Context, id string) error
	DecrementarLikes(ctx context.Context, id string) error
	GetMapPoints(ctx context.Context, filtros ReporteFiltros) ([]entity.ReporteMascota, error)
}
