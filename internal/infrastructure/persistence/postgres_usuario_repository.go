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
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetByEmail(ctx context.Context, email string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetByTelefono(ctx context.Context, telefono string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "telefono = ?", telefono).Error; err != nil {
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

	// Filtro por Rol (buscando por slug en la tabla relacionada)
	if filters.Rol != "" {
		query = query.Joins("JOIN roles ON roles.id_role = usuarios.id_rol")
		if filters.Rol == "staff" {
			query = query.Where("roles.slug IN (?, ?)", "admin", "moderator")
		} else {
			query = query.Where("roles.slug = ?", filters.Rol)
		}
	}

	// Filtro por Estado
	if filters.Estado != "" {
		switch filters.Estado {
		case "BANEADO":
			query = query.Where("esta_baneado = ?", true)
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
	if err := query.Preload("Role").Order("creado_en DESC").Limit(limit).Offset(offset).Find(&usuarios).Error; err != nil {
		return nil, 0, err
	}

	return usuarios, total, nil
}


func (r *postgresUsuarioRepository) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	var stats repository.UsuarioStats
	threshold := time.Now().Add(-5 * time.Minute)
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE esta_baneado = true) AS baneados,
			COUNT(*) FILTER (WHERE esta_baneado = false) AS desbaneados,
			COUNT(roles.id_role) FILTER (WHERE roles.slug = 'admin') AS admins,
			COUNT(roles.id_role) FILTER (WHERE roles.slug = 'moderator') AS moderators,
			COUNT(*) FILTER (WHERE ultimo_ping >= ?) AS activos
		FROM usuarios
		LEFT JOIN roles ON roles.id_role = usuarios.id_role
	`, threshold).Scan(&stats).Error
	return stats, err
}

func (r *postgresUsuarioRepository) Update(ctx context.Context, usuario *entity.Usuario) error {
	updates := map[string]interface{}{
		"nombre":          usuario.Nombre,
		"email":           usuario.Email,
		"telefono":        usuario.Telefono,
		"departamento":    usuario.Departamento,
		"ciudad":          usuario.Ciudad,
		"provincia":       usuario.Provincia,
		"distrito":        usuario.Distrito,
		"bio":             usuario.Bio,
		"foto_perfil":     usuario.FotoPerfil,
		"id_role":          usuario.IDRol,
		"esta_baneado":    usuario.EstaBaneado,
		"dni_verificado":  usuario.DNIVerificado,
		"recovery_code":   usuario.RecoveryCode,
		"recovery_expires": usuario.RecoveryExpires,
		"actualizado_en":  usuario.ActualizadoEn,
	}
	// Solo actualizar password si viene con valor
	if usuario.Password != "" {
		updates["password"] = usuario.Password
	}
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", usuario.IDUsuario).
		Updates(updates).Error
}

func (r *postgresUsuarioRepository) UpdateBaneadoStatus(ctx context.Context, id string, estaBaneado bool, hasta *time.Time) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Updates(map[string]interface{}{
			"esta_baneado":  estaBaneado,
			"baneado_hasta": hasta,
		}).Error
}

func (r *postgresUsuarioRepository) AddRestriccion(ctx context.Context, id string, restriccion entity.Restriccion) error {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return err
	}

	// Evitar duplicados del mismo tipo, actualizar si ya existe
	found := false
	for i, res := range usuario.Restricciones {
		if res.Tipo == restriccion.Tipo {
			usuario.Restricciones[i] = restriccion
			found = true
			break
		}
	}
	if !found {
		usuario.Restricciones = append(usuario.Restricciones, restriccion)
	}

	return r.db.WithContext(ctx).Model(&usuario).Update("restricciones", usuario.Restricciones).Error
}

func (r *postgresUsuarioRepository) RemoveRestriccion(ctx context.Context, id string, tipo string) error {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return err
	}

	newRestricciones := entity.RestriccionList{}
	for _, res := range usuario.Restricciones {
		if res.Tipo != tipo {
			newRestricciones = append(newRestricciones, res)
		}
	}

	return r.db.WithContext(ctx).Model(&usuario).Update("restricciones", newRestricciones).Error
}



func (r *postgresUsuarioRepository) UpdateUltimoPing(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Updates(map[string]interface{}{
			"ultimo_ping": now,
		}).Error
}

func (r *postgresUsuarioRepository) ClearUltimoPing(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("ultimo_ping", nil).Error
}



func (r *postgresUsuarioRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id_usuario = ?", id).Delete(&entity.Usuario{}).Error
}

func (r *postgresUsuarioRepository) UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("permisos", permisos).Error
}

func (r *postgresUsuarioRepository) UpdatePassword(ctx context.Context, id string, hashedPass string) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("password", hashedPass).Error
}




