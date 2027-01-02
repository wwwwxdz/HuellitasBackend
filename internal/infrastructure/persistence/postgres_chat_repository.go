package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresChatRepository struct {
	db *gorm.DB
}

func NewPostgresChatRepository(db *gorm.DB) repository.ChatRepository {
	return &postgresChatRepository{db: db}
}

// CrearOObtener devuelve el chat personal existente entre dos usuarios o lo crea.
// Normaliza el orden de los IDs para evitar duplicados (A-B == B-A).
func (r *postgresChatRepository) CrearOObtener(ctx context.Context, idUno, idDos string) (*entity.Chat, error) {
	u1, u2 := idUno, idDos
	if u1 > u2 {
		u1, u2 = u2, u1
	}

	var existing entity.Chat
	err := r.db.WithContext(ctx).
		Where("id_organizacion IS NULL AND ((id_usuario_uno = ? AND id_usuario_dos = ?) OR (id_usuario_uno = ? AND id_usuario_dos = ?))", u1, u2, u2, u1).
		First(&existing).Error
	if err == nil && existing.IDChat != "" {
		_ = r.MostrarChat(ctx, existing.IDChat)
		return r.GetByID(ctx, existing.IDChat)
	}

	chat := &entity.Chat{
		IDChat:       uuid.New().String(),
		IDUsuarioUno: u1,
		IDUsuarioDos: u2,
		CreadoEn:     time.Now(),
	}
	if err := r.db.WithContext(ctx).Create(chat).Error; err != nil {
		// Posible condición de carrera: reintentar búsqueda
		if rErr := r.db.WithContext(ctx).
			Where("id_organizacion IS NULL AND ((id_usuario_uno = ? AND id_usuario_dos = ?) OR (id_usuario_uno = ? AND id_usuario_dos = ?))", u1, u2, u2, u1).
			First(&existing).Error; rErr == nil && existing.IDChat != "" {
			return r.GetByID(ctx, existing.IDChat)
		}
		return nil, err
	}
	return r.GetByID(ctx, chat.IDChat)
}

// CrearOObtenerConOrganizacion devuelve el chat existente entre un ciudadano y una organización o lo crea.
func (r *postgresChatRepository) CrearOObtenerConOrganizacion(ctx context.Context, idCiudadano, idOrganizacion, idCreadorOrg string) (*entity.Chat, error) {
	var existing entity.Chat
	err := r.db.WithContext(ctx).
		Where("id_usuario_uno = ? AND id_organizacion = ?", idCiudadano, idOrganizacion).
		First(&existing).Error
	if err == nil && existing.IDChat != "" {
		_ = r.MostrarChat(ctx, existing.IDChat)
		return r.GetByID(ctx, existing.IDChat)
	}

	orgIDCopy := idOrganizacion
	chat := &entity.Chat{
		IDChat:         uuid.New().String(),
		IDUsuarioUno:   idCiudadano,
		IDUsuarioDos:   idCreadorOrg,
		IDOrganizacion: &orgIDCopy,
		CreadoEn:       time.Now(),
	}
	if err := r.db.WithContext(ctx).Create(chat).Error; err != nil {
		if rErr := r.db.WithContext(ctx).
			Where("id_usuario_uno = ? AND id_organizacion = ?", idCiudadano, idOrganizacion).
			First(&existing).Error; rErr == nil && existing.IDChat != "" {
			return r.GetByID(ctx, existing.IDChat)
		}
		return nil, err
	}
	return r.GetByID(ctx, chat.IDChat)
}

func (r *postgresChatRepository) GetByID(ctx context.Context, idChat string) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.db.WithContext(ctx).
		Preload("UsuarioUno").
		Preload("UsuarioDos").
		Preload("Organizacion", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id_organizacion", "nombre", "slug", "tipo", "logo_url", "verificada", "ubicacion_texto", "estado")
		}).
		Where("id_chat = ?", idChat).
		First(&chat).Error
	if err != nil {
		return nil, err
	}

	threshold := time.Now().Add(-90 * time.Second)
	if chat.UsuarioUno.UltimoPing != nil {
		chat.UsuarioUno.Activo = chat.UsuarioUno.UltimoPing.After(threshold)
	}
	if chat.UsuarioDos.UltimoPing != nil {
		chat.UsuarioDos.Activo = chat.UsuarioDos.UltimoPing.After(threshold)
	}

	return &chat, nil
}

type chatListRow struct {
	IDChat               string     `gorm:"column:id_chat"`
	CreadoEn             time.Time  `gorm:"column:creado_en"`
	IDOrganizacion       *string    `gorm:"column:id_organizacion"`
	OrgNombre            *string    `gorm:"column:org_nombre"`
	OrgSlug              *string    `gorm:"column:org_slug"`
	OrgTipo              *string    `gorm:"column:org_tipo"`
	OrgLogo              *string    `gorm:"column:org_logo"`
	OrgVerificada        *bool      `gorm:"column:org_verificada"`
	OrgUbicacion         *string    `gorm:"column:org_ubicacion"`
	OtherID              string     `gorm:"column:other_id"`
	OtherNombre          string     `gorm:"column:other_nombre"`
	OtherFoto            *string    `gorm:"column:other_foto"`
	OtherUltimoPing      *time.Time `gorm:"column:other_ultimo_ping"`
	UltimoMensajeTexto   *string    `gorm:"column:ultimo_mensaje_texto"`
	UltimoMensajeHora    *time.Time `gorm:"column:ultimo_mensaje_hora"`
	UltimoMensajeRemID   *string    `gorm:"column:ultimo_mensaje_remitente"`
	UltimoMensajeOrgRem  *string    `gorm:"column:ultimo_mensaje_org_remitente"`
	UltimoMensajeLeido   *bool      `gorm:"column:ultimo_mensaje_leido"`
	MensajesSinLeer      int        `gorm:"column:mensajes_sin_leer"`
}

func mapChatListRows(rows []chatListRow, viewerUserID string) []entity.Chat {
	threshold := time.Now().Add(-90 * time.Second)
	chats := make([]entity.Chat, len(rows))

	for i, res := range rows {
		otherFoto := ""
		if res.OtherFoto != nil {
			otherFoto = *res.OtherFoto
		}

		ch := entity.Chat{
			IDChat:          res.IDChat,
			CreadoEn:        res.CreadoEn,
			IDOrganizacion:  res.IDOrganizacion,
			IDUsuarioUno:    viewerUserID,
			IDUsuarioDos:    res.OtherID,
			MensajesSinLeer: res.MensajesSinLeer,
			UsuarioUno: entity.Usuario{
				IDUsuario: viewerUserID,
			},
			UsuarioDos: entity.Usuario{
				IDUsuario:  res.OtherID,
				Nombre:     res.OtherNombre,
				FotoPerfil: otherFoto,
				UltimoPing: res.OtherUltimoPing,
				Activo:     res.OtherUltimoPing != nil && res.OtherUltimoPing.After(threshold),
			},
		}

		if res.IDOrganizacion != nil && *res.IDOrganizacion != "" && res.OrgNombre != nil {
			org := &entity.Organizacion{
				IDOrganizacion: *res.IDOrganizacion,
				Nombre:         *res.OrgNombre,
			}
			if res.OrgSlug != nil {
				org.Slug = *res.OrgSlug
			}
			if res.OrgTipo != nil {
				org.Tipo = *res.OrgTipo
			}
			if res.OrgLogo != nil {
				org.LogoURL = *res.OrgLogo
			}
			if res.OrgVerificada != nil {
				org.Verificada = *res.OrgVerificada
			}
			if res.OrgUbicacion != nil {
				org.UbicacionTexto = *res.OrgUbicacion
			}
			ch.Organizacion = org
		}

		if res.UltimoMensajeTexto != nil && res.UltimoMensajeHora != nil {
			remID := ""
			if res.UltimoMensajeRemID != nil {
				remID = *res.UltimoMensajeRemID
			}
			leido := res.MensajesSinLeer == 0
			if res.UltimoMensajeLeido != nil {
				leido = *res.UltimoMensajeLeido
			}
			ch.Mensajes = []entity.Mensaje{
				{
					IDChat:                  res.IDChat,
					IDRemitente:             remID,
					IDOrganizacionRemitente: res.UltimoMensajeOrgRem,
					Contenido:               *res.UltimoMensajeTexto,
					CreadoEn:                *res.UltimoMensajeHora,
					Leido:                   leido,
				},
			}
		}

		chats[i] = ch
	}

	return chats
}

// GetMisChats devuelve chats personales + chats iniciados como ciudadano con organizaciones.
func (r *postgresChatRepository) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	var rows []chatListRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id_chat,
			c.creado_en,
			c.id_organizacion,
			o.nombre AS org_nombre,
			o.slug AS org_slug,
			o.tipo AS org_tipo,
			o.logo_url AS org_logo,
			o.verificada AS org_verificada,
			o.ubicacion_texto AS org_ubicacion,
			other_u.id_usuario AS other_id,
			other_u.nombre AS other_nombre,
			other_u.foto_perfil AS other_foto,
			other_u.ultimo_ping AS other_ultimo_ping,
			lm.contenido AS ultimo_mensaje_texto,
			lm.creado_en AS ultimo_mensaje_hora,
			lm.id_remitente AS ultimo_mensaje_remitente,
			lm.id_organizacion_remitente AS ultimo_mensaje_org_remitente,
			lm.leido AS ultimo_mensaje_leido,
			COALESCE((
				SELECT COUNT(*)
				FROM mensajes m
				WHERE m.id_chat = c.id_chat
				  AND m.leido = false
				  AND (
					(c.id_organizacion IS NULL AND m.id_remitente <> ?)
					OR (c.id_organizacion IS NOT NULL AND m.id_organizacion_remitente IS NOT NULL)
				  )
			), 0) AS mensajes_sin_leer
		FROM chats c
		LEFT JOIN organizaciones o ON o.id_organizacion = c.id_organizacion
		JOIN usuarios other_u ON other_u.id_usuario = CASE
			WHEN c.id_usuario_uno = ? THEN c.id_usuario_dos
			ELSE c.id_usuario_uno
		END
		LEFT JOIN LATERAL (
			SELECT m.contenido, m.creado_en, m.id_remitente, m.id_organizacion_remitente, m.leido
			FROM mensajes m
			WHERE m.id_chat = c.id_chat
			ORDER BY m.creado_en DESC
			LIMIT 1
		) lm ON true
		WHERE (
			c.id_organizacion IS NULL AND (
				(c.id_usuario_uno = ? AND c.oculto_por_uno = false)
				OR (c.id_usuario_dos = ? AND c.oculto_por_dos = false)
			)
		) OR (
			c.id_organizacion IS NOT NULL
			AND c.id_usuario_uno = ?
			AND c.oculto_por_uno = false
		)
		ORDER BY COALESCE(lm.creado_en, c.creado_en) DESC
	`, idUsuario, idUsuario, idUsuario, idUsuario, idUsuario).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return mapChatListRows(rows, idUsuario), nil
}

// GetChatsByOrganizacion devuelve los chats de la bandeja compartida de una organización.
func (r *postgresChatRepository) GetChatsByOrganizacion(ctx context.Context, idOrganizacion string) ([]entity.Chat, error) {
	var rows []chatListRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id_chat,
			c.creado_en,
			c.id_organizacion,
			o.nombre AS org_nombre,
			o.slug AS org_slug,
			o.tipo AS org_tipo,
			o.logo_url AS org_logo,
			o.verificada AS org_verificada,
			o.ubicacion_texto AS org_ubicacion,
			ciudadano.id_usuario AS other_id,
			ciudadano.nombre AS other_nombre,
			ciudadano.foto_perfil AS other_foto,
			ciudadano.ultimo_ping AS other_ultimo_ping,
			lm.contenido AS ultimo_mensaje_texto,
			lm.creado_en AS ultimo_mensaje_hora,
			lm.id_remitente AS ultimo_mensaje_remitente,
			lm.id_organizacion_remitente AS ultimo_mensaje_org_remitente,
			lm.leido AS ultimo_mensaje_leido,
			COALESCE((
				SELECT COUNT(*)
				FROM mensajes m
				WHERE m.id_chat = c.id_chat
				  AND m.leido = false
				  AND m.id_organizacion_remitente IS NULL
			), 0) AS mensajes_sin_leer
		FROM chats c
		JOIN organizaciones o ON o.id_organizacion = c.id_organizacion
		JOIN usuarios ciudadano ON ciudadano.id_usuario = c.id_usuario_uno
		LEFT JOIN LATERAL (
			SELECT m.contenido, m.creado_en, m.id_remitente, m.id_organizacion_remitente, m.leido
			FROM mensajes m
			WHERE m.id_chat = c.id_chat
			ORDER BY m.creado_en DESC
			LIMIT 1
		) lm ON true
		WHERE c.id_organizacion = ?
		  AND c.oculto_por_org = false
		ORDER BY COALESCE(lm.creado_en, c.creado_en) DESC
	`, idOrganizacion).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return mapChatListRows(rows, ""), nil
}

func (r *postgresChatRepository) CrearMensaje(ctx context.Context, m *entity.Mensaje) error {
	if m.IDMensaje == "" {
		m.IDMensaje = uuid.New().String()
	}
	if m.CreadoEn.IsZero() {
		m.CreadoEn = time.Now()
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	_ = r.MostrarChat(ctx, m.IDChat)
	return nil
}

func (r *postgresChatRepository) GetMensajes(ctx context.Context, idChat, _ string, limit, offset int) ([]entity.Mensaje, int64, error) {
	type msgRow struct {
		TotalCount              int64      `gorm:"column:total_count"`
		IDMensaje               string     `gorm:"column:id_mensaje"`
		IDRemitente             string     `gorm:"column:id_remitente"`
		IDOrganizacionRemitente *string    `gorm:"column:id_organizacion_remitente"`
		RemitenteNom            string     `gorm:"column:remitente_nombre"`
		RemitenteFoto           *string    `gorm:"column:remitente_foto"`
		Contenido               string     `gorm:"column:contenido"`
		Tipo                    string     `gorm:"column:tipo"`
		IDReporte               *string    `gorm:"column:id_reporte"`
		ReporteNom              *string    `gorm:"column:reporte_nombre"`
		ReporteFoto             *string    `gorm:"column:reporte_foto"`
		Leido                   bool       `gorm:"column:leido"`
		CreadoEn                time.Time  `gorm:"column:creado_en"`
		RemitentePing           *time.Time `gorm:"column:remitente_ultimo_ping"`
	}

	var results []msgRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) OVER() AS total_count,
			m.id_mensaje,
			m.id_remitente,
			m.id_organizacion_remitente,
			u.nombre AS remitente_nombre,
			u.foto_perfil AS remitente_foto,
			m.contenido,
			m.tipo,
			m.id_reporte_mascota AS id_reporte,
			rm.nombre AS reporte_nombre,
			(
				SELECT im.url
				FROM imagen_mascotas im
				WHERE im.id_reporte_mascota = m.id_reporte_mascota
				ORDER BY im.es_principal DESC, im.orden ASC
				LIMIT 1
			) AS reporte_foto,
			m.leido,
			m.creado_en,
			u.ultimo_ping AS remitente_ultimo_ping
		FROM mensajes m
		JOIN usuarios u ON u.id_usuario = m.id_remitente
		LEFT JOIN reporte_mascotas rm ON rm.id_reporte_mascota = m.id_reporte_mascota
		WHERE m.id_chat = ?
		ORDER BY m.creado_en DESC
		LIMIT ? OFFSET ?
	`, idChat, limit, offset).Scan(&results).Error

	if err != nil {
		return nil, 0, err
	}

	if len(results) == 0 {
		return []entity.Mensaje{}, 0, nil
	}

	mensajes := make([]entity.Mensaje, len(results))
	total := results[0].TotalCount
	threshold := time.Now().Add(-90 * time.Second)

	for i, res := range results {
		remitenteFoto := ""
		if res.RemitenteFoto != nil {
			remitenteFoto = *res.RemitenteFoto
		}

		msg := entity.Mensaje{
			IDMensaje:               res.IDMensaje,
			IDChat:                  idChat,
			IDRemitente:             res.IDRemitente,
			IDOrganizacionRemitente: res.IDOrganizacionRemitente,
			Contenido:               res.Contenido,
			Tipo:                    res.Tipo,
			Leido:                   res.Leido,
			CreadoEn:                res.CreadoEn,
			Remitente: entity.Usuario{
				IDUsuario:  res.IDRemitente,
				Nombre:     res.RemitenteNom,
				FotoPerfil: remitenteFoto,
				UltimoPing: res.RemitentePing,
				Activo:     res.RemitentePing != nil && res.RemitentePing.After(threshold),
			},
		}

		if res.IDReporte != nil {
			msg.IDReporteMascota = res.IDReporte
			nombreReporte := "Reporte no disponible"
			if res.ReporteNom != nil {
				nombreReporte = *res.ReporteNom
			}
			fotoReporte := ""
			if res.ReporteFoto != nil {
				fotoReporte = *res.ReporteFoto
			}
			msg.ReporteMascota = &entity.ReporteMascota{
				IDReporteMascota: *res.IDReporte,
				Nombre:           nombreReporte,
				Imagenes: []entity.ImagenMascota{
					{URL: fotoReporte},
				},
			}
		}
		mensajes[i] = msg
	}

	for i, j := 0, len(mensajes)-1; i < j; i, j = i+1, j-1 {
		mensajes[i], mensajes[j] = mensajes[j], mensajes[i]
	}

	return mensajes, total, nil
}

func (r *postgresChatRepository) MarcarLeidos(ctx context.Context, idChat, idUsuario string, isOrgChat bool) error {
	if isOrgChat {
		// El ciudadano marca como leídos los mensajes enviados por la organización
		return r.db.WithContext(ctx).
			Model(&entity.Mensaje{}).
			Where("id_chat = ? AND id_organizacion_remitente IS NOT NULL AND leido = false", idChat).
			Update("leido", true).Error
	}
	return r.db.WithContext(ctx).
		Model(&entity.Mensaje{}).
		Where("id_chat = ? AND id_remitente != ? AND leido = false", idChat, idUsuario).
		Update("leido", true).Error
}

func (r *postgresChatRepository) MarcarLeidosComoOrganizacion(ctx context.Context, idChat string) error {
	return r.db.WithContext(ctx).
		Model(&entity.Mensaje{}).
		Where("id_chat = ? AND id_organizacion_remitente IS NULL AND leido = false", idChat).
		Update("leido", true).Error
}

func (r *postgresChatRepository) GetMensajeByID(ctx context.Context, idMensaje string) (*entity.Mensaje, error) {
	var m entity.Mensaje
	err := r.db.WithContext(ctx).
		Preload("Remitente").
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Preload("ReporteMascota.Usuario").
		Where("id_mensaje = ?", idMensaje).
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *postgresChatRepository) OcultarChat(ctx context.Context, idChat, idUsuario string) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE chats
		SET oculto_por_uno = CASE WHEN id_usuario_uno = ? THEN true ELSE oculto_por_uno END,
		    oculto_por_dos = CASE WHEN id_usuario_dos = ? THEN true ELSE oculto_por_dos END
		WHERE id_chat = ?
	`, idUsuario, idUsuario, idChat).Error
}

func (r *postgresChatRepository) OcultarChatPorOrganizacion(ctx context.Context, idChat string) error {
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ?", idChat).
		Update("oculto_por_org", true).Error
}

func (r *postgresChatRepository) MostrarChat(ctx context.Context, idChat string) error {
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ?", idChat).
		Updates(map[string]interface{}{
			"oculto_por_uno": false,
			"oculto_por_dos": false,
			"oculto_por_org": false,
		}).Error
}

func (r *postgresChatRepository) ExisteBloqueoEntre(ctx context.Context, idUno, idDos string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Raw(`
		SELECT EXISTS(
			SELECT 1
			FROM usuario_bloqueados
			WHERE (id_usuario_que_bloquea = ? AND id_usuario_que_es_bloqueado = ?)
			   OR (id_usuario_que_bloquea = ? AND id_usuario_que_es_bloqueado = ?)
		)
	`, idUno, idDos, idDos, idUno).Scan(&exists).Error
	return exists, err
}

func (r *postgresChatRepository) GetUnreadCount(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM mensajes m
		JOIN chats c ON c.id_chat = m.id_chat
		WHERE m.leido = false
		  AND (
			(c.id_organizacion IS NULL AND m.id_remitente <> ? AND (
				(c.id_usuario_uno = ? AND c.oculto_por_uno = false)
				OR (c.id_usuario_dos = ? AND c.oculto_por_dos = false)
			))
			OR (c.id_organizacion IS NOT NULL AND c.id_usuario_uno = ? AND c.oculto_por_uno = false AND m.id_organizacion_remitente IS NOT NULL)
		  )
	`, idUsuario, idUsuario, idUsuario, idUsuario).Scan(&count).Error
	return count, err
}

func (r *postgresChatRepository) GetUnreadCountByOrganizacion(ctx context.Context, idOrganizacion string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM mensajes m
		JOIN chats c ON c.id_chat = m.id_chat
		WHERE c.id_organizacion = ?
		  AND c.oculto_por_org = false
		  AND m.leido = false
		  AND m.id_organizacion_remitente IS NULL
	`, idOrganizacion).Scan(&count).Error
	return count, err
}
