package repository

import (
	"context"
	"mascotas/internal/domain/entity"
	"time"
)

type UsuarioFilters struct {
	Search    string
	Rol       string
	Estado    string
	Periodo   string
	StartDate string // formato YYYY-MM-DD
	EndDate   string // formato YYYY-MM-DD
}

type UsuarioRepository interface {
	Create(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetForAuth(ctx context.Context, id string) (*entity.Usuario, error)
	GetBasicByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetByEmail(ctx context.Context, email string) (*entity.Usuario, error)
	GetByTelefono(ctx context.Context, telefono string) (*entity.Usuario, error)
	GetAll(ctx context.Context, limit, offset int, filters UsuarioFilters) ([]entity.Usuario, int64, error)
	GetStats(ctx context.Context) (UsuarioStats, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
	UpdateBaneadoStatus(ctx context.Context, id string, estaBaneado bool, hasta *time.Time) error
	AddRestriccion(ctx context.Context, id string, restriccion entity.Restriccion) error
	RemoveRestriccion(ctx context.Context, id string, tipo string) error
	UpdateUltimoPing(ctx context.Context, id string) error
	ClearUltimoPing(ctx context.Context, id string) error
	UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error
	UpdatePassword(ctx context.Context, id string, hashedPass string) error
	UpdateFCMToken(ctx context.Context, id string, token string) error
	UpdatePreferenciasNotificacion(ctx context.Context, id string, prefs entity.PreferenciasNotificacion) error
	FindUsersByAreaOfInterest(ctx context.Context, lat, lng float64, idAutor string, estado *int, idEspecie string) ([]entity.Usuario, error)
	SearchMentions(ctx context.Context, query string, limit int) ([]entity.Usuario, error)
	GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error)
	Delete(ctx context.Context, id string) error
	GetActividad(ctx context.Context, idUsuario string, limit, offset int, tipo string) ([]UsuarioActividadItem, int64, error)
	RegistrarEventoModeracion(ctx context.Context, idModerador, accion, tipoObjetivo, idObjetivo, razon string) error
}

type UsuarioActividadItem struct {
	ID          string         `json:"id"`
	Tipo        string         `json:"tipo"`
	Severidad   string         `json:"severidad"`
	Titulo      string         `json:"titulo"`
	Descripcion string         `json:"descripcion"`
	Fecha       time.Time      `json:"fecha"`
	IP          string         `json:"ip"`
	Metadata    map[string]any `json:"metadata"`
}

type UsuarioStats struct {
	Total       int64 `gorm:"column:total"`
	Baneados    int64 `gorm:"column:baneados"`
	Desbaneados int64 `gorm:"column:desbaneados"`
	Admins      int64 `gorm:"column:admins"`
	Moderators  int64 `gorm:"column:moderators"`
	Activos     int64 `gorm:"column:activos"`
}

