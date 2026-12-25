package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresChatRepository struct {
	db *gorm.DB
}

func NewPostgresChatRepository(db *gorm.DB) repository.ChatRepository {
	return &postgresChatRepository{db: db}
}

// CrearOObtener devuelve el chat existente entre dos usuarios o lo crea.
// Normaliza el orden de los IDs para evitar duplicados (A-B == B-A).
func (r *postgresChatRepository) CrearOObtener(ctx context.Context, idUno, idDos string) (*entity.Chat, error) {
	var result struct {
		IDChat       string    `gorm:"column:id_chat"`
		IDUsuarioUno string    `gorm:"column:id_usuario_uno"`
		IDUsuarioDos string    `gorm:"column:id_usuario_dos"`
		CreadoEn     time.Time `gorm:"column:creado_en"`
		U1Nombre     string    `gorm:"column:u1_nombre"`
		U1Foto       *string   `gorm:"column:u1_foto"`
		U2Nombre     string    `gorm:"column:u2_nombre"`
		U2Foto       *string   `gorm:"column:u2_foto"`
	}

	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_o_crear_chat(?, ?)", idUno, idDos).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	u1Foto := ""
	if result.U1Foto != nil {
		u1Foto = *result.U1Foto
	}
	u2Foto := ""
	if result.U2Foto != nil {
		u2Foto = *result.U2Foto
	}

	chat := &entity.Chat{
		IDChat:       result.IDChat,
		IDUsuarioUno: result.IDUsuarioUno,
		IDUsuarioDos: result.IDUsuarioDos,
		CreadoEn:     result.CreadoEn,
		UsuarioUno: entity.Usuario{
			IDUsuario:  result.IDUsuarioUno,
			Nombre:     result.U1Nombre,
			FotoPerfil: u1Foto,
		},
		UsuarioDos: entity.Usuario{
			IDUsuario:  result.IDUsuarioDos,
			Nombre:     result.U2Nombre,
			FotoPerfil: u2Foto,
		},
	}

	// Completar estado online (ultimo_ping) de ambos participantes
	var pings []struct {
		IDUsuario  string     `gorm:"column:id_usuario"`
		UltimoPing *time.Time `gorm:"column:ultimo_ping"`
	}
	if errPing := r.db.WithContext(ctx).
		Table("usuarios").
		Select("id_usuario, ultimo_ping").
		Where("id_usuario IN ?", []string{result.IDUsuarioUno, result.IDUsuarioDos}).
		Scan(&pings).Error; errPing == nil {
		for _, p := range pings {
			if p.IDUsuario == chat.UsuarioUno.IDUsuario {
				chat.UsuarioUno.UltimoPing = p.UltimoPing
			} else if p.IDUsuario == chat.UsuarioDos.IDUsuario {
				chat.UsuarioDos.UltimoPing = p.UltimoPing
			}
		}
	}

	return chat, nil
}

func (r *postgresChatRepository) GetByID(ctx context.Context, idChat string) (*entity.Chat, error) {
	var chat entity.Chat
	err := r.db.WithContext(ctx).
		Preload("UsuarioUno").
		Preload("UsuarioDos").
		Where("id_chat = ?", idChat).
		First(&chat).Error
	if err != nil {
		return nil, err
	}
	
	// Calcular estado activo para ambos usuarios (umbral unificado de 90s)
	threshold := time.Now().Add(-90 * time.Second)
	if chat.UsuarioUno.UltimoPing != nil {
		chat.UsuarioUno.Activo = chat.UsuarioUno.UltimoPing.After(threshold)
	}
	if chat.UsuarioDos.UltimoPing != nil {
		chat.UsuarioDos.Activo = chat.UsuarioDos.UltimoPing.After(threshold)
	}
	
	return &chat, nil
}

// GetMisChats devuelve todos los chats del usuario con el último mensaje de cada uno,
// utilizando un Stored Procedure para máxima eficiencia.
func (r *postgresChatRepository) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	type chatSPResult struct {
		IDChat              string     `gorm:"column:id_chat"`
		AmigoID             string     `gorm:"column:amigo_id"`
		AmigoNombre         string     `gorm:"column:amigo_nombre"`
		AmigoFoto           *string    `gorm:"column:amigo_foto"`
		AmigoOnline         bool       `gorm:"column:amigo_online"`
		UltimoMensajeTexto  *string    `gorm:"column:ultimo_mensaje_texto"`
		UltimoMensajeHora   *time.Time `gorm:"column:ultimo_mensaje_hora"`
		EnviadoPorMi        bool       `gorm:"column:enviado_por_mi"`
		MensajesSinLeer     int        `gorm:"column:mensajes_sin_leer"`
	}

	var results []chatSPResult
	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_mis_chats_v2(?)", idUsuario).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	chats := make([]entity.Chat, len(results))
	for i, res := range results {
		// En v2, 'amigo' es siempre la otra persona
		idUno, idDos := idUsuario, res.AmigoID
		
		amigoFoto := ""
		if res.AmigoFoto != nil {
			amigoFoto = *res.AmigoFoto
		}

		chats[i] = entity.Chat{
			IDChat:          res.IDChat,
			IDUsuarioUno:    idUno,
			IDUsuarioDos:    idDos,
			MensajesSinLeer: res.MensajesSinLeer,
			UsuarioUno: entity.Usuario{
				IDUsuario: idUno,
			},
			UsuarioDos: entity.Usuario{
				IDUsuario:  res.AmigoID,
				Nombre:     res.AmigoNombre,
				FotoPerfil: amigoFoto,
				Activo:     res.AmigoOnline,
			},
		}

		// Solo agregar el mensaje si existe
		if res.UltimoMensajeTexto != nil {
			msg := entity.Mensaje{
				IDChat:    res.IDChat,
				Contenido: *res.UltimoMensajeTexto,
				CreadoEn:  *res.UltimoMensajeHora,
				Leido:     res.MensajesSinLeer == 0 || res.EnviadoPorMi,
			}
			chats[i].Mensajes = []entity.Mensaje{msg}
		}
	}

	return chats, nil
}

func (r *postgresChatRepository) CrearMensaje(ctx context.Context, m *entity.Mensaje) error {
	var result struct {
		IDMensaje string    `gorm:"column:id_mensaje"`
		CreadoEn  time.Time `gorm:"column:creado_en"`
	}

	err := r.db.WithContext(ctx).Raw(
		"SELECT id_mensaje, creado_en FROM fn_enviar_mensaje(?, ?, ?, ?, ?)",
		m.IDChat,
		m.IDRemitente,
		m.Contenido,
		m.Tipo,
		m.IDReporteMascota,
	).Scan(&result).Error

	if err == nil {
		m.IDMensaje = result.IDMensaje
		m.CreadoEn = result.CreadoEn
	}
	return err
}

func (r *postgresChatRepository) GetMensajes(ctx context.Context, idChat, idUsuario string, limit, offset int) ([]entity.Mensaje, int64, error) {
	type msgSPResult struct {
		TotalCount     int64      `gorm:"column:total_count"`
		IDMensaje      string     `gorm:"column:id_mensaje"`
		IDRemitente    string     `gorm:"column:id_remitente"`
		RemitenteNom   string     `gorm:"column:remitente_nombre"`
		RemitenteFoto  *string    `gorm:"column:remitente_foto"`
		Contenido      string     `gorm:"column:contenido"`
		Tipo           string     `gorm:"column:tipo"`
		IDReporte      *string    `gorm:"column:id_reporte"`
		ReporteNom     *string    `gorm:"column:reporte_nombre"`
		ReporteFoto    *string    `gorm:"column:reporte_foto"`
		Leido          bool       `gorm:"column:leido"`
		CreadoEn       time.Time  `gorm:"column:creado_en"`
		RemitentePing  *time.Time `gorm:"column:remitente_ultimo_ping"`
	}

	var results []msgSPResult
	err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_obtener_mensajes_chat(?, ?, ?, ?)",
		idChat,
		idUsuario,
		limit,
		offset,
	).Scan(&results).Error

	if err != nil {
		return nil, 0, err
	}

	if len(results) == 0 {
		return []entity.Mensaje{}, 0, nil
	}

	mensajes := make([]entity.Mensaje, len(results))
	total := results[0].TotalCount

	for i, res := range results {
		remitenteFoto := ""
		if res.RemitenteFoto != nil {
			remitenteFoto = *res.RemitenteFoto
		}

		msg := entity.Mensaje{
			IDMensaje:   res.IDMensaje,
			IDChat:      idChat,
			IDRemitente: res.IDRemitente,
			Contenido:   res.Contenido,
			Tipo:        res.Tipo,
			Leido:       res.Leido,
			CreadoEn:    res.CreadoEn,
			Remitente: entity.Usuario{
				IDUsuario:  res.IDRemitente,
				Nombre:     res.RemitenteNom,
				FotoPerfil: remitenteFoto,
				UltimoPing: res.RemitentePing,
				Activo:     res.RemitentePing != nil && res.RemitentePing.After(time.Now().Add(-90*time.Second)),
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

func (r *postgresChatRepository) MarcarLeidos(ctx context.Context, idChat, idUsuario string) error {
	return r.db.WithContext(ctx).
		Model(&entity.Mensaje{}).
		Where("id_chat = ? AND id_remitente != ? AND leido = false", idChat, idUsuario).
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
	return r.db.WithContext(ctx).Exec("SELECT fn_ocultar_chat(?, ?)", idChat, idUsuario).Error
}

func (r *postgresChatRepository) MostrarChat(ctx context.Context, idChat string) error {
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ?", idChat).
		Updates(map[string]interface{}{
			"oculto_por_uno": false,
			"oculto_por_dos": false,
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
		  AND m.id_remitente <> ?
		  AND (
			(c.id_usuario_uno = ? AND c.oculto_por_uno = false)
			OR (c.id_usuario_dos = ? AND c.oculto_por_dos = false)
		  )
	`, idUsuario, idUsuario, idUsuario).Scan(&count).Error
	return count, err
}
