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
		if filters.Rol == "staff" {
			query = query.Where("rol IN (?, ?)", "admin", "moderator")
		} else {
			query = query.Where("rol = ?", filters.Rol)
		}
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

	// Filtro por Periodo (Pre-definido)
	if filters.Periodo != "" && filters.Periodo != "all" {
		var since time.Time
		switch filters.Periodo {
		case "1d":
			since = time.Now().AddDate(0, 0, -1)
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
	} else if filters.StartDate != "" {
		// Filtro por Rango Personalizado
		start, err := time.Parse("2006-01-02", filters.StartDate)
		if err == nil {
			query = query.Where("creado_en >= ?", start)
		}

		if filters.EndDate != "" {
			end, err := time.Parse("2006-01-02", filters.EndDate)
			if err == nil {
				// Añadir 23h 59m 59s para incluir todo el día final
				end = end.Add(24 * time.Hour).Add(-time.Second)
				query = query.Where("creado_en <= ?", end)
			}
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


func (r *postgresUsuarioRepository) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	var stats repository.UsuarioStats
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE activo = true) AS activos,
			COUNT(*) FILTER (WHERE activo = false) AS inactivos,
			COUNT(*) FILTER (WHERE esta_baneado = true) AS baneados,
			COUNT(*) FILTER (WHERE esta_baneado = false) AS desbaneados,
			COUNT(*) FILTER (WHERE rol = 'admin') AS admins,
			COUNT(*) FILTER (WHERE rol = 'moderator') AS moderators
		FROM usuarios
	`).Scan(&stats).Error
	return stats, err
}

func (r *postgresUsuarioRepository) Update(ctx context.Context, usuario *entity.Usuario) error {
	updates := map[string]interface{}{
		"nombre":          usuario.Nombre,
		"email":           usuario.Email,
		"telefono":        usuario.Telefono,
		"departamento":    usuario.Departamento,
		"provincia":       usuario.Provincia,
		"distrito":        usuario.Distrito,
		"bio":             usuario.Bio,
		"foto_perfil":     usuario.FotoPerfil,
		"rol":             usuario.Rol,
		"activo":          usuario.Activo,
		"esta_baneado":    usuario.EstaBaneado,
		"dni_verificado":  usuario.DNIVerificado,
		"actualizado_en":  usuario.ActualizadoEn,
	}
	// Solo actualizar password si viene con valor
	if usuario.Password != "" {
		updates["password"] = usuario.Password
	}
	return r.db.WithContext(ctx).Model(usuario).
		Where("id_usuario = ?", usuario.IDUsuario).
		Updates(updates).Error
}

func (r *postgresUsuarioRepository) UpdateBaneadoStatus(ctx context.Context, id string, estaBaneado bool) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("esta_baneado", estaBaneado).Error
}

func (r *postgresUsuarioRepository) UpdateActivo(ctx context.Context, id string, activo bool) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("activo", activo).Error
}

func (r *postgresUsuarioRepository) UpdateUltimoPing(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Updates(map[string]interface{}{
			"ultimo_ping": now,
			"activo":      true,
		}).Error
}

func (r *postgresUsuarioRepository) DesactivarInactivos(ctx context.Context, timeout time.Duration) error {
	limite := time.Now().Add(-timeout)
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("activo = ? AND (ultimo_ping IS NULL OR ultimo_ping < ?)", true, limite).
		Update("activo", false).Error
}

func (r *postgresUsuarioRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id_usuario = ?", id).Delete(&entity.Usuario{}).Error
}

func (r *postgresUsuarioRepository) UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("permisos", permisos).Error
}




