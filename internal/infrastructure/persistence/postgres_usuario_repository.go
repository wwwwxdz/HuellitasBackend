package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)


type postgresUsuarioRepository struct {
	db *gorm.DB
}

func NewPostgresUsuarioRepository(db *gorm.DB) repository.UsuarioRepository {
	return &postgresUsuarioRepository{db}
}

func (r *postgresUsuarioRepository) Create(ctx context.Context, usuario *entity.Usuario) error {
	return r.db.WithContext(ctx).Create(usuario).Error
}

func (r *postgresUsuarioRepository) GetByID(ctx context.Context, id string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetByEmail(ctx context.Context, email string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error) {
	var usuarios []entity.Usuario
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Usuario{})

	// Filtro por texto (Nombre, Email, Bio)
	if filters.Search != "" {
		searchText := "%" + filters.Search + "%"
		query = query.Where("nombre ILIKE ? OR email ILIKE ? OR bio ILIKE ?", searchText, searchText, searchText)
	}

	// Filtro por Rol
	if filters.Rol != "" {
		query = query.Where("rol = ?", filters.Rol)
	}

	// Filtro por Estado
	if filters.Estado != "" {
		switch filters.Estado {
		case "ACTIVO":
			query = query.Where("esta_baneado = ? AND activo = ?", false, true)
		case "BANEADO":
			query = query.Where("esta_baneado = ?", true)
		case "INACTIVO":
			query = query.Where("activo = ? AND esta_baneado = ?", false, false)
		}
	}

	// Filtro por Periodo
	if filters.Periodo != "" && filters.Periodo != "all" {
		var since time.Time
		switch filters.Periodo {
		case "7d":
			since = time.Now().AddDate(0, 0, -7)
		case "30d":
			since = time.Now().AddDate(0, 0, -30)
		case "90d":
			since = time.Now().AddDate(0, 0, -90)
		}
		if !since.IsZero() {
			query = query.Where("creado_en >= ?", since)
		}
	}

	// Obtener total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Obtener paginados (orden descendente por fecha de creación)
	if err := query.Order("creado_en DESC").Limit(limit).Offset(offset).Find(&usuarios).Error; err != nil {
		return nil, 0, err
	}

	return usuarios, total, nil
}


func (r *postgresUsuarioRepository) Update(ctx context.Context, usuario *entity.Usuario) error {
	return r.db.WithContext(ctx).Model(usuario).Updates(usuario).Error
}




