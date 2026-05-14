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

// CrearOObtener devuelve el chat existente entre dos usuarios o lo crea.
// Normaliza el orden de los IDs para evitar duplicados (A-B == B-A).
func (r *postgresChatRepository) CrearOObtener(ctx context.Context, idUno, idDos string) (*entity.Chat, error) {
	var chat entity.Chat

	err := r.db.WithContext(ctx).
		Preload("UsuarioUno").
		Preload("UsuarioDos").
		Where(
			"(id_usuario_uno = ? AND id_usuario_dos = ?) OR (id_usuario_uno = ? AND id_usuario_dos = ?)",
			idUno, idDos, idDos, idUno,
		).
		First(&chat).Error

	if err == nil {
		return &chat, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// No existe → crear
	id := uuid.New().String()

	nuevo := entity.Chat{
		IDChat:       id,
		IDUsuarioUno: idUno,
		IDUsuarioDos: idDos,
		CreadoEn:     time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(&nuevo).Error; err != nil {
		return nil, err
	}

	// Recargar con relaciones
	return r.GetByID(ctx, nuevo.IDChat)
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
	return &chat, nil
}

// GetMisChats devuelve todos los chats del usuario con el último mensaje de cada uno,
// utilizando un Stored Procedure para máxima eficiencia.
func (r *postgresChatRepository) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	type chatSPResult struct {
		IDChat         string     `gorm:"column:id_chat"`
		IDUsuarioUno   string     `gorm:"column:id_usuario_uno"`
		IDUsuarioDos   string     `gorm:"column:id_usuario_dos"`
		OcultoPorUno   bool       `gorm:"column:oculto_por_uno"`
		OcultoPorDos   bool       `gorm:"column:oculto_por_dos"`
		CreadoEn       time.Time  `gorm:"column:creado_en"`
		U1Nombre       string     `gorm:"column:u1_nombre"`
		U1FotoPerfil   string     `gorm:"column:u1_foto_perfil"`
		U2Nombre       string     `gorm:"column:u2_nombre"`
		U2FotoPerfil   string     `gorm:"column:u2_foto_perfil"`
		MIDMensaje     *string    `gorm:"column:m_id_mensaje"`
		MContenido     *string    `gorm:"column:m_contenido"`
		MTipo          *string    `gorm:"column:m_tipo"`
		MCreadoEn      *time.Time `gorm:"column:m_creado_en"`
		MIDRemitente   *string    `gorm:"column:m_id_remitente"`
		MLeido         *bool      `gorm:"column:m_leido"`
	}

	var results []chatSPResult
	err := r.db.WithContext(ctx).Raw("SELECT * FROM fn_obtener_mis_chats(?)", idUsuario).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	chats := make([]entity.Chat, len(results))
	for i, res := range results {
		chats[i] = entity.Chat{
			IDChat:       res.IDChat,
			IDUsuarioUno: res.IDUsuarioUno,
			IDUsuarioDos: res.IDUsuarioDos,
			OcultoPorUno: res.OcultoPorUno,
			OcultoPorDos: res.OcultoPorDos,
			CreadoEn:     res.CreadoEn,
			UsuarioUno: entity.Usuario{
				IDUsuario:  res.IDUsuarioUno,
				Nombre:     res.U1Nombre,
				FotoPerfil: res.U1FotoPerfil,
			},
			UsuarioDos: entity.Usuario{
				IDUsuario:  res.IDUsuarioDos,
				Nombre:     res.U2Nombre,
				FotoPerfil: res.U2FotoPerfil,
			},
		}

		// Solo agregar el mensaje si existe
		if res.MIDMensaje != nil {
			msg := entity.Mensaje{
				IDMensaje:   *res.MIDMensaje,
				IDChat:      res.IDChat,
				IDRemitente: *res.MIDRemitente,
				Contenido:   *res.MContenido,
				Tipo:        *res.MTipo,
				Leido:       *res.MLeido,
				CreadoEn:    *res.MCreadoEn,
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
		TotalCount     int64     `gorm:"column:total_count"`
		IDMensaje      string    `gorm:"column:id_mensaje"`
		IDRemitente    string    `gorm:"column:id_remitente"`
		RemitenteNom   string    `gorm:"column:remitente_nombre"`
		RemitenteFoto  string    `gorm:"column:remitente_foto"`
		Contenido      string    `gorm:"column:contenido"`
		Tipo           string    `gorm:"column:tipo"`
		IDReporte      *string   `gorm:"column:id_reporte"`
		ReporteNom     *string   `gorm:"column:reporte_nombre"`
		ReporteFoto    *string   `gorm:"column:reporte_foto"`
		Leido          bool      `gorm:"column:leido"`
		CreadoEn       time.Time `gorm:"column:creado_en"`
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
				FotoPerfil: res.RemitenteFoto,
			},
		}

		if res.IDReporte != nil {
			msg.IDReporteMascota = res.IDReporte
			msg.ReporteMascota = &entity.ReporteMascota{
				IDReporteMascota: *res.IDReporte,
				Nombre:           *res.ReporteNom,
				Imagenes: []entity.ImagenMascota{
					{URL: *res.ReporteFoto},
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
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ? AND id_usuario_uno = ?", idChat, idUsuario).
		Update("oculto_por_uno", true).
		Or("id_chat = ? AND id_usuario_dos = ?", idChat, idUsuario).
		Update("oculto_por_dos", true).Error
}

func (r *postgresChatRepository) MostrarChat(ctx context.Context, idChat string) error {
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ?", idChat).
		Updates(map[string]interface{}{
			"oculto_por_uno": false,
			"oculto_por_dos": false,
		}).Error
}
