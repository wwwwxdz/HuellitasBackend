package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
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
	// Manejar id_role como NULL si viene vacío para evitar fallos de FK
	data := map[string]interface{}{
		"id_usuario":    usuario.IDUsuario,
		"nombre":        usuario.Nombre,
		"email":         usuario.Email,
		"telefono":      usuario.Telefono,
		"password":      usuario.Password,
		"departamento":  usuario.Departamento,
		"ciudad":        usuario.Ciudad,
		"provincia":     usuario.Provincia,
		"distrito":      usuario.Distrito,
		"foto_perfil":   usuario.FotoPerfil,
		"bio":           usuario.Bio,
		"dni_verificado": usuario.DNIVerificado,
		"esta_baneado":   usuario.EstaBaneado,
		"ubicacion":     usuario.Ubicacion,
		"radio":         usuario.Radio,
		"creado_en":      usuario.CreadoEn,
		"actualizado_en": usuario.ActualizadoEn,
		"recovery_code":   usuario.RecoveryCode,
		"recovery_expires": usuario.RecoveryExpires,
		"ultimo_cambio_nombre": usuario.UltimoCambioNombre,
	}

	if usuario.IDRol == "" {
		data["id_role"] = nil
	} else {
		data["id_role"] = usuario.IDRol
	}

	return r.db.WithContext(ctx).Model(&entity.Usuario{}).Create(data).Error
}

func (r *postgresUsuarioRepository) GetByID(ctx context.Context, id string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return nil, err
	}

	var reportesCount int64
	if err := r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).Where("id_usuario = ?", id).Count(&reportesCount).Error; err == nil {
		usuario.ReportesCreados = reportesCount
	}

	var denunciasHechasCount int64
	if err := r.db.WithContext(ctx).Model(&entity.Denuncia{}).Where("id_denunciante = ?", id).Count(&denunciasHechasCount).Error; err == nil {
		usuario.DenunciasHechas = denunciasHechasCount
	}

	var denunciasRecibidasCount int64
	if err := r.db.WithContext(ctx).Model(&entity.Denuncia{}).Where(
		"(tipo_objetivo = 'perfil' AND id_objetivo = ?) OR "+
			"(tipo_objetivo = 'reporte' AND id_objetivo IN (SELECT id_reporte_mascota FROM reporte_mascotas WHERE id_usuario = ?)) OR "+
			"(tipo_objetivo = 'comentario' AND id_objetivo IN (SELECT id_comentario FROM comentario_reportes WHERE id_usuario = ?))",
		id, id, id,
	).Count(&denunciasRecibidasCount).Error; err == nil {
		usuario.DenunciasRecibidas = denunciasRecibidasCount
	}

	r.checkAndReleaseBan(ctx, &usuario)
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetByEmail(ctx context.Context, email string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	emailClean := strings.ToLower(strings.TrimSpace(email))
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "LOWER(email) = ?", emailClean).Error; err != nil {
		return nil, err
	}
	r.checkAndReleaseBan(ctx, &usuario)
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetByTelefono(ctx context.Context, telefono string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).Preload("Role").First(&usuario, "telefono = ?", telefono).Error; err != nil {
		return nil, err
	}
	r.checkAndReleaseBan(ctx, &usuario)
	return &usuario, nil
}

func (r *postgresUsuarioRepository) GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error) {
	type usuarioSPResult struct {
		TotalCount  int64      `gorm:"column:total_count"`
		IDUsuario   string     `gorm:"column:id_usuario"`
		Nombre      string     `gorm:"column:nombre"`
		Email       string     `gorm:"column:email"`
		Telefono    string     `gorm:"column:telefono"`
		FotoPerfil  string     `gorm:"column:foto_perfil"`
		EstaBaneado bool       `gorm:"column:esta_baneado"`
		CreadoEn    time.Time  `gorm:"column:creado_en"`
		UltimoPing  *time.Time `gorm:"column:ultimo_ping"`
		RolNombre   string     `gorm:"column:rol_nombre"`
		RolSlug     string     `gorm:"column:rol_slug"`
	}

	var startDate, endDate *time.Time

	// 1. Procesar Periodo / Fechas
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
			startDate = &since
		}
	} else if filters.StartDate != "" {
		start, err := time.Parse("2006-01-02", filters.StartDate)
		if err == nil {
			startDate = &start
		}
		if filters.EndDate != "" {
			end, err := time.Parse("2006-01-02", filters.EndDate)
			if err == nil {
				fullEnd := end.Add(24 * time.Hour).Add(-time.Second)
				endDate = &fullEnd
			}
		}
	}

	// 2. Ejecutar SP
	var results []usuarioSPResult
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_buscar_usuarios_admin(?, ?, ?, ?, ?, ?, ?)",
		nilIfEmpty(filters.Search),
		nilIfEmpty(filters.Rol),
		nilIfEmpty(filters.Estado),
		startDate,
		endDate,
		limit,
		offset,
	).Scan(&results).Error

	if err != nil {
		return nil, 0, err
	}

	if len(results) == 0 {
		return []entity.Usuario{}, 0, nil
	}

	// 3. Mapear resultados
	usuarios := make([]entity.Usuario, len(results))
	total := results[0].TotalCount

	for i, res := range results {
		usuarios[i] = entity.Usuario{
			IDUsuario:   res.IDUsuario,
			Nombre:      res.Nombre,
			Email:       res.Email,
			Telefono:    res.Telefono,
			FotoPerfil:  res.FotoPerfil,
			EstaBaneado: res.EstaBaneado,
			CreadoEn:    res.CreadoEn,
			UltimoPing:  res.UltimoPing,
			Role: &entity.Role{
				Nombre: res.RolNombre,
				Slug:   res.RolSlug,
			},
		}
	}

	return usuarios, total, nil
}


func (r *postgresUsuarioRepository) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	var stats repository.UsuarioStats
	threshold := time.Now().Add(-90 * time.Second)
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
		"esta_baneado":    usuario.EstaBaneado,
		"dni_verificado":  usuario.DNIVerificado,
		"ubicacion":       usuario.Ubicacion,
		"radio":           usuario.Radio,
		"recovery_code":   usuario.RecoveryCode,
		"recovery_expires": usuario.RecoveryExpires,
		"ultimo_cambio_nombre": usuario.UltimoCambioNombre,
		"actualizado_en":  usuario.ActualizadoEn,
	}

	if usuario.IDRol == "" {
		updates["id_role"] = nil
	} else {
		updates["id_role"] = usuario.IDRol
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

	if usuario.Restricciones == nil {
		usuario.Restricciones = make(entity.RestriccionesMap)
	}

	// Guardar en el nuevo formato mapa con clave Tipo
	usuario.Restricciones[restriccion.Tipo] = entity.RestriccionDetalle{
		Activo:       true,
		Motivo:       restriccion.Razon,
		BaneadoEn:    restriccion.CreadoEn,
		BaneadoHasta: restriccion.Hasta,
		BaneadoPor:   restriccion.BaneadoPor,
	}

	return r.db.WithContext(ctx).Model(&usuario).Update("restricciones", usuario.Restricciones).Error
}

func (r *postgresUsuarioRepository) RemoveRestriccion(ctx context.Context, id string, tipo string) error {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return err
	}

	if usuario.Restricciones != nil {
		// Levantar castigo antes de tiempo: "activo": false en el JSONB, manteniendo el historial del incidente
		if det, ok := usuario.Restricciones[tipo]; ok {
			det.Activo = false
			usuario.Restricciones[tipo] = det
		}
	}

	return r.db.WithContext(ctx).Model(&usuario).Update("restricciones", usuario.Restricciones).Error
}



func (r *postgresUsuarioRepository) UpdateUltimoPing(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		UpdateColumn("ultimo_ping", time.Now().UTC()).Error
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

func (r *postgresUsuarioRepository) UpdateFCMToken(ctx context.Context, id string, token string) error {
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Update("fcm_token", token).Error
}

func (r *postgresUsuarioRepository) FindUsersByAreaOfInterest(ctx context.Context, lat, lng float64, idAutor string) ([]entity.Usuario, error) {
	var usuarios []entity.Usuario
	// Usamos el Stored Procedure para una búsqueda espacial optimizada
	err := r.db.WithContext(ctx).Raw(
		"SELECT id_usuario, nombre, email, fcm_token FROM fn_obtener_usuarios_para_alerta_mascota(?, ?, ?::uuid)",
		lat, lng, nilIfEmpty(idAutor),
	).Scan(&usuarios).Error
	return usuarios, err
}

func (r *postgresUsuarioRepository) SearchMentions(ctx context.Context, query string, limit int) ([]entity.Usuario, error) {
	var usuarios []entity.Usuario
	searchText := "%" + query + "%"
	err := r.db.WithContext(ctx).
		Select("id_usuario, nombre, foto_perfil").
		Where("nombre ILIKE ?", searchText).
		Order("nombre ASC").
		Limit(limit).
		Find(&usuarios).Error
	return usuarios, err
}

func (r *postgresUsuarioRepository) GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error) {
	var usuarios []entity.Usuario
	if len(names) == 0 {
		return usuarios, nil
	}
	
	// Convertir nombres a minúsculas para búsqueda insensiva
	lowerNames := make([]string, len(names))
	for i, n := range names {
		lowerNames[i] = strings.ToLower(n)
	}

	err := r.db.WithContext(ctx).
		Select("id_usuario, nombre").
		Where("LOWER(nombre) IN ?", lowerNames).
		Find(&usuarios).Error
	return usuarios, err
}

func (r *postgresUsuarioRepository) checkAndReleaseBan(ctx context.Context, usuario *entity.Usuario) {
	if usuario == nil {
		return
	}
	if usuario.EstaBaneado && usuario.BaneadoHasta != nil && usuario.BaneadoHasta.Before(time.Now()) {
		err := r.db.WithContext(ctx).Model(&entity.Usuario{}).
			Where("id_usuario = ?", usuario.IDUsuario).
			Updates(map[string]interface{}{
				"esta_baneado":  false,
				"baneado_hasta": nil,
			}).Error
		if err == nil {
			usuario.EstaBaneado = false
			usuario.BaneadoHasta = nil
		}
	}
}

