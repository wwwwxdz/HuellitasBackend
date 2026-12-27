package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const ultimoPingThrottle = 25 * time.Second

type postgresUsuarioRepository struct {
	db         *gorm.DB
	pingMu     sync.Mutex
	lastPingAt map[string]time.Time
}

func NewPostgresUsuarioRepository(db *gorm.DB) repository.UsuarioRepository {
	return &postgresUsuarioRepository{
		db:         db,
		lastPingAt: make(map[string]time.Time),
	}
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
		"foto_portada":  usuario.FotoPortada,
		"bio":           usuario.Bio,
		"dni_verificado": usuario.DNIVerificado,
		"is_verificado":  usuario.DNIVerificado,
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
		data["id_role"] = "c0000000-0000-0000-0000-000000000002"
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

	var reportesCount, denunciasHechasCount, denunciasRecibidasCount int64
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		var c int64
		if err := r.db.WithContext(ctx).Model(&entity.ReporteMascota{}).Where("id_usuario = ?", id).Count(&c).Error; err == nil {
			reportesCount = c
		}
	}()

	go func() {
		defer wg.Done()
		var c int64
		if err := r.db.WithContext(ctx).Model(&entity.Denuncia{}).Where("id_denunciante = ?", id).Count(&c).Error; err == nil {
			denunciasHechasCount = c
		}
	}()

	go func() {
		defer wg.Done()
		var c int64
		if err := r.db.WithContext(ctx).Model(&entity.Denuncia{}).Where(
			"(tipo_objetivo = 'perfil' AND id_objetivo = ?) OR "+
				"(tipo_objetivo = 'reporte' AND id_objetivo IN (SELECT id_reporte_mascota FROM reporte_mascotas WHERE id_usuario = ?)) OR "+
				"(tipo_objetivo = 'comentario' AND id_objetivo IN (SELECT id_comentario FROM comentario_reportes WHERE id_usuario = ?))",
			id, id, id,
		).Count(&c).Error; err == nil {
			denunciasRecibidasCount = c
		}
	}()

	wg.Wait()
	usuario.ReportesCreados = reportesCount
	usuario.DenunciasHechas = denunciasHechasCount
	usuario.DenunciasRecibidas = denunciasRecibidasCount

	r.checkAndReleaseBan(ctx, &usuario)
	return &usuario, nil
}

// GetBasicByID obtiene únicamente la fila del usuario sin preload de rol ni conteos pesados.
func (r *postgresUsuarioRepository) GetBasicByID(ctx context.Context, id string) (*entity.Usuario, error) {
	var usuario entity.Usuario
	if err := r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", id).Error; err != nil {
		return nil, err
	}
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
	ids := make([]string, len(results))
	total := results[0].TotalCount

	for i, res := range results {
		ids[i] = res.IDUsuario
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

	// 4. Completar estado de verificación DNI desde tabla usuarios (el SP no retorna estas columnas)
	var verifRows []struct {
		IDUsuario     string `gorm:"column:id_usuario"`
		DNIVerificado bool   `gorm:"column:dni_verificado"`
		IsVerificado  bool   `gorm:"column:is_verificado"`
	}
	if errVerif := r.db.WithContext(ctx).
		Table("usuarios").
		Select("id_usuario, dni_verificado, is_verificado").
		Where("id_usuario IN ?", ids).
		Scan(&verifRows).Error; errVerif == nil {
		verifMap := make(map[string]bool, len(verifRows))
		for _, v := range verifRows {
			verifMap[v.IDUsuario] = v.DNIVerificado || v.IsVerificado
		}
		for i := range usuarios {
			verified := verifMap[usuarios[i].IDUsuario]
			usuarios[i].DNIVerificado = verified
			usuarios[i].IsVerificado = verified
		}
	}

	return usuarios, total, nil
}


func (r *postgresUsuarioRepository) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	var stats repository.UsuarioStats
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE esta_baneado = true) AS baneados,
			COUNT(*) FILTER (WHERE esta_baneado = false) AS desbaneados,
			COUNT(roles.id_role) FILTER (WHERE roles.slug = 'admin') AS admins,
			COUNT(roles.id_role) FILTER (WHERE roles.slug = 'moderator') AS moderators,
			COUNT(*) FILTER (WHERE ultimo_ping >= NOW() - INTERVAL '90 seconds') AS activos
		FROM usuarios
		LEFT JOIN roles ON roles.id_role = usuarios.id_role
	`).Scan(&stats).Error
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
		"foto_portada":    usuario.FotoPortada,
		"esta_baneado":    usuario.EstaBaneado,
		"dni_verificado":  usuario.DNIVerificado,
		"is_verificado":   usuario.DNIVerificado,
		"ubicacion":                 usuario.Ubicacion,
		"radio":                     usuario.Radio,
		"preferencias_notificacion": usuario.PreferenciasNotificacion,
		"recovery_code":             usuario.RecoveryCode,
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
	now := time.Now().UTC()

	r.pingMu.Lock()
	if last, ok := r.lastPingAt[id]; ok && now.Sub(last) < ultimoPingThrottle {
		r.pingMu.Unlock()
		return nil
	}
	r.lastPingAt[id] = now
	r.pingMu.Unlock()

	err := r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		UpdateColumn("ultimo_ping", gorm.Expr("NOW()")).Error
	if err != nil {
		// Si falla la BD, revertimos la marca en memoria para permitir reintento
		r.pingMu.Lock()
		delete(r.lastPingAt, id)
		r.pingMu.Unlock()
	}
	return err
}

func (r *postgresUsuarioRepository) ClearUltimoPing(ctx context.Context, id string) error {
	r.pingMu.Lock()
	delete(r.lastPingAt, id)
	r.pingMu.Unlock()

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

func (r *postgresUsuarioRepository) UpdatePreferenciasNotificacion(ctx context.Context, id string, prefs entity.PreferenciasNotificacion) error {
	prefs.Normalize()
	return r.db.WithContext(ctx).Model(&entity.Usuario{}).
		Where("id_usuario = ?", id).
		Updates(map[string]interface{}{
			"preferencias_notificacion": prefs,
			"actualizado_en":            time.Now(),
		}).Error
}

func (r *postgresUsuarioRepository) FindUsersByAreaOfInterest(ctx context.Context, lat, lng float64, idAutor string, estado *int, idEspecie string) ([]entity.Usuario, error) {
	var usuarios []entity.Usuario
	// Usamos el Stored Procedure PostGIS con filtros de preferencias de notificación, estado y especie
	err := r.db.WithContext(ctx).Raw(
		"SELECT id_usuario, nombre, email, fcm_token FROM fn_obtener_usuarios_para_alerta_mascota(?, ?, ?::uuid, ?, ?::uuid)",
		lat, lng, nilIfEmpty(idAutor), estado, nilIfEmpty(idEspecie),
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
		Select("id_usuario, nombre, fcm_token, preferencias_notificacion").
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

func (r *postgresUsuarioRepository) GetActividad(ctx context.Context, idUsuario string, limit, offset int, tipo string) ([]repository.UsuarioActividadItem, int64, error) {
	var items []repository.UsuarioActividadItem

	// 1. Obtener usuario para hitos estructurales
	var usuario entity.Usuario
	_ = r.db.WithContext(ctx).First(&usuario, "id_usuario = ?", idUsuario).Error

	// 2. Consultar tabla registro_usos si existe
	type rawUso struct {
		IDRegistroUso string    `gorm:"column:id_registro_uso"`
		Accion        string    `gorm:"column:accion"`
		EntidadTipo   string    `gorm:"column:entidad_tipo"`
		IDEntidad     string    `gorm:"column:id_entidad"`
		IP            string    `gorm:"column:ip"`
		CreadoEn      time.Time `gorm:"column:creado_en"`
	}
	var usos []rawUso
	_ = r.db.WithContext(ctx).Table("registro_usos").
		Where("id_usuario = ?", idUsuario).
		Order("creado_en DESC").
		Limit(50).
		Scan(&usos).Error

	for _, u := range usos {
		item := repository.UsuarioActividadItem{
			ID:       u.IDRegistroUso,
			Fecha:    u.CreadoEn,
			IP:       u.IP,
			Metadata: map[string]any{"entidad_tipo": u.EntidadTipo, "id_entidad": u.IDEntidad},
		}

		switch u.Accion {
		case "login_exitoso":
			item.Tipo = "seguridad"
			item.Severidad = "info"
			item.Titulo = "Inicio de Sesión"
			item.Descripcion = "Sesión iniciada correctamente"
			if u.IP != "" {
				item.Descripcion += " • IP: " + u.IP
			}
		case "login_fallido", "login_bloqueado":
			item.Tipo = "seguridad"
			item.Severidad = "warn"
			item.Titulo = "Intento de Login Bloqueado"
			item.Descripcion = "Intento de acceso denegado"
			if u.IP != "" {
				item.Descripcion += " • IP: " + u.IP
			}
		case "cambio_password":
			item.Tipo = "seguridad"
			item.Severidad = "warn"
			item.Titulo = "Contraseña Actualizada"
			item.Descripcion = "Credencial de seguridad modificada"
		case "cambio_email":
			item.Tipo = "seguridad"
			item.Severidad = "warn"
			item.Titulo = "Perfil Actualizado"
			item.Descripcion = "Email de cuenta actualizado"
		case "cambio_telefono":
			item.Tipo = "seguridad"
			item.Severidad = "info"
			item.Titulo = "Perfil Actualizado"
			item.Descripcion = "Teléfono de contacto modificado"
		case "publicar_reporte":
			item.Tipo = "actividad"
			item.Severidad = "info"
			item.Titulo = "Reporte de Mascota Publicado"
			item.Descripcion = "Nuevo caso registrado en el sistema"
		case "marcar_reunido":
			item.Tipo = "actividad"
			item.Severidad = "success"
			item.Titulo = "Mascota Reunida 🎉"
			item.Descripcion = "Caso resuelto con éxito y devuelto a su familia"
		case "comparar_ia":
			item.Tipo = "actividad"
			item.Severidad = "info"
			item.Titulo = "Búsqueda con IA"
			item.Descripcion = "Comparación biométrica ejecutada"
		default:
			item.Tipo = "actividad"
			item.Severidad = "info"
			item.Titulo = strings.ReplaceAll(strings.Title(u.Accion), "_", " ")
			item.Descripcion = "Acción realizada por el usuario"
		}
		items = append(items, item)
	}

	// 3. Consultar moderaciones aplicadas sobre este usuario
	type rawMod struct {
		IDModeracion string    `gorm:"column:id_moderacion"`
		Accion       string    `gorm:"column:accion"`
		Razon        string    `gorm:"column:razon"`
		DiasBaneado  *int64    `gorm:"column:dias_baneado"`
		CreadoEn     time.Time `gorm:"column:creado_en"`
	}
	var mods []rawMod
	_ = r.db.WithContext(ctx).Table("registro_moderacions").
		Where("tipo_objetivo = 'usuario' AND id_objetivo = ?", idUsuario).
		Order("creado_en DESC").
		Limit(50).
		Scan(&mods).Error

	hasDNIEvent := false
	for _, m := range mods {
		item := repository.UsuarioActividadItem{
			ID:       m.IDModeracion,
			Tipo:     "moderacion",
			Fecha:    m.CreadoEn,
			Metadata: map[string]any{"razon": m.Razon},
		}

		if m.Accion == "banear_usuario" {
			item.Severidad = "danger"
			item.Titulo = "Baneo Notificado por Email"
			if m.Razon != "" {
				item.Descripcion = "Sanción aplicada: " + m.Razon
			} else {
				item.Descripcion = "Cuenta suspendida temporalmente"
			}
		} else if m.Accion == "desbanear_usuario" {
			item.Severidad = "success"
			item.Titulo = "Baneo Levantado"
			if m.Razon != "" {
				item.Descripcion = "Reactivación: " + m.Razon
			} else {
				item.Descripcion = "Cuenta restablecida por Staff"
			}
		} else if m.Accion == "verificar_dni" {
			hasDNIEvent = true
			item.Severidad = "success"
			item.Titulo = "DNI Verificado con Éxito"
			if m.Razon != "" {
				item.Descripcion = m.Razon
			} else {
				item.Descripcion = "Identidad verificada por el Staff"
			}
		} else if m.Accion == "revocar_dni" {
			hasDNIEvent = true
			item.Severidad = "warn"
			item.Titulo = "DNI Verificado Revocado"
			if m.Razon != "" {
				item.Descripcion = m.Razon
			} else {
				item.Descripcion = "El Staff retiró la verificación de DNI"
			}
		} else if m.Accion == "cambiar_rol" {
			item.Severidad = "info"
			item.Titulo = "Cambio de Rol Asignado"
			if m.Razon != "" {
				item.Descripcion = m.Razon
			} else {
				item.Descripcion = "Rol del usuario actualizado por el Staff"
			}
		} else {
			item.Severidad = "warn"
			item.Titulo = "Acción Disciplinaria"
			item.Descripcion = m.Accion + ": " + m.Razon
		}
		items = append(items, item)
	}

	// 4. Hitos estructurales de seguridad si el usuario existe
	if usuario.IDUsuario != "" {
		if (usuario.DNIVerificado || usuario.IsVerificado) && !hasDNIEvent {
			items = append(items, repository.UsuarioActividadItem{
				ID:          "dni-" + usuario.IDUsuario,
				Tipo:        "moderacion",
				Severidad:   "success",
				Titulo:      "DNI Verificado con Éxito",
				Descripcion: "Identidad verificada por el Staff",
				Fecha:       usuario.ActualizadoEn,
			})
		}
		if usuario.EstaBaneado {
			items = append(items, repository.UsuarioActividadItem{
				ID:          "ban-" + usuario.IDUsuario,
				Tipo:        "moderacion",
				Severidad:   "danger",
				Titulo:      "Baneo Activo",
				Descripcion: "Cuenta actualmente suspendida",
				Fecha:       usuario.ActualizadoEn,
			})
		}
		if usuario.UltimoLogin != nil && !usuario.UltimoLogin.IsZero() {
			items = append(items, repository.UsuarioActividadItem{
				ID:          "login-" + usuario.IDUsuario,
				Tipo:        "seguridad",
				Severidad:   "info",
				Titulo:      "Último Inicio de Sesión",
				Descripcion: "Acceso registrado a la plataforma",
				Fecha:       *usuario.UltimoLogin,
			})
		}
		if !usuario.CreadoEn.IsZero() {
			items = append(items, repository.UsuarioActividadItem{
				ID:          "create-" + usuario.IDUsuario,
				Tipo:        "seguridad",
				Severidad:   "info",
				Titulo:      "Cuenta Creada",
				Descripcion: "Registro completado en Huellitas",
				Fecha:       usuario.CreadoEn,
			})
		}
	}

	// 5. Filtrar por tipo si aplica
	var filtered []repository.UsuarioActividadItem
	for _, it := range items {
		if tipo == "" || tipo == "todos" || it.Tipo == tipo {
			filtered = append(filtered, it)
		}
	}

	// 6. Ordenar por Fecha descendente (burbuja/sort simple)
	for i := 0; i < len(filtered); i++ {
		for j := i + 1; j < len(filtered); j++ {
			if filtered[i].Fecha.Before(filtered[j].Fecha) {
				filtered[i], filtered[j] = filtered[j], filtered[i]
			}
		}
	}

	total := int64(len(filtered))

	// 7. Paginación
	if offset > len(filtered) {
		return []repository.UsuarioActividadItem{}, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[offset:end], total, nil
}

func (r *postgresUsuarioRepository) RegistrarEventoModeracion(ctx context.Context, idModerador, accion, tipoObjetivo, idObjetivo, razon string) error {
	idMod := uuid.New().String()
	registro := map[string]interface{}{
		"id_moderacion":        idMod,
		"id_usuario_moderador": idModerador,
		"accion":               accion,
		"tipo_objetivo":        tipoObjetivo,
		"id_objetivo":          idObjetivo,
		"razon":                razon,
		"creado_en":            time.Now(),
	}
	return r.db.WithContext(ctx).Table("registro_moderacions").Create(registro).Error
}



