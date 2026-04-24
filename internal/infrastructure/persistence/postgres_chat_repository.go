package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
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
	id, err := gonanoid.New(10)
	if err != nil {
		return nil, err
	}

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
// ordenados por el mensaje más reciente.
func (r *postgresChatRepository) GetMisChats(ctx context.Context, idUsuario string) ([]entity.Chat, error) {
	var chats []entity.Chat

	err := r.db.WithContext(ctx).
		Preload("UsuarioUno").
		Preload("UsuarioDos").
		Preload("Mensajes", func(db *gorm.DB) *gorm.DB {
			// Solo el último mensaje para la vista previa
			return db.
				Where("id_mensaje IN (SELECT id_mensaje FROM mensajes m2 WHERE m2.id_chat = mensajes.id_chat ORDER BY creado_en DESC LIMIT 1)").
				Order("creado_en DESC")
		}).
		Where("(id_usuario_uno = ? AND oculto_por_uno = false) OR (id_usuario_dos = ? AND oculto_por_dos = false)", idUsuario, idUsuario).
		Order(`(
			SELECT MAX(creado_en) FROM mensajes
			WHERE mensajes.id_chat = chats.id_chat
		) DESC NULLS LAST`).
		Find(&chats).Error

	return chats, err
}

func (r *postgresChatRepository) CrearMensaje(ctx context.Context, m *entity.Mensaje) error {
	id, err := gonanoid.New(10)
	if err != nil {
		return err
	}
	m.IDMensaje = id
	m.CreadoEn = time.Now()
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *postgresChatRepository) GetMensajes(ctx context.Context, idChat string, limit, offset int) ([]entity.Mensaje, int64, error) {
	var mensajes []entity.Mensaje
	var total int64

	r.db.WithContext(ctx).Model(&entity.Mensaje{}).Where("id_chat = ?", idChat).Count(&total)

	err := r.db.WithContext(ctx).
		Preload("Remitente").
		Preload("ReporteMascota").
		Preload("ReporteMascota.Imagenes").
		Preload("ReporteMascota.Usuario").
		Where("id_chat = ?", idChat).
		Order("creado_en DESC").
		Limit(limit).
		Offset(offset).
		Find(&mensajes).Error

	// Invertir para que lleguen en orden cronológico (más antiguo primero)
	for i, j := 0, len(mensajes)-1; i < j; i, j = i+1, j-1 {
		mensajes[i], mensajes[j] = mensajes[j], mensajes[i]
	}

	return mensajes, total, err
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
	// Actualizar solo el flag correspondiente al usuario
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ? AND id_usuario_uno = ?", idChat, idUsuario).
		Update("oculto_por_uno", true).
		Or("id_chat = ? AND id_usuario_dos = ?", idChat, idUsuario).
		Update("oculto_por_dos", true).Error
}

func (r *postgresChatRepository) MostrarChat(ctx context.Context, idChat string) error {
	// Hacer visible para ambos
	return r.db.WithContext(ctx).Model(&entity.Chat{}).
		Where("id_chat = ?", idChat).
		Updates(map[string]interface{}{
			"oculto_por_uno": false,
			"oculto_por_dos": false,
		}).Error
}
