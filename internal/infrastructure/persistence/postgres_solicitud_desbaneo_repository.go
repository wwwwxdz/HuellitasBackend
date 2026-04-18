package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresSolicitudDesbaNeoRepository struct {
	db *gorm.DB
}

func NewPostgresSolicitudDesbaNeoRepository(db *gorm.DB) repository.SolicitudDesbaNeoRepository {
	return &postgresSolicitudDesbaNeoRepository{db}
}

func (r *postgresSolicitudDesbaNeoRepository) Create(ctx context.Context, s *entity.SolicitudDesbaneo) error {
	s.IDSolicitudDesbaneo = uuid.New().String()
	s.CreadoEn = time.Now()
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *postgresSolicitudDesbaNeoRepository) GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error) {
	var s entity.SolicitudDesbaneo
	err := r.db.WithContext(ctx).
		Preload("Usuario").
		Preload("Moderador").
		Where("id_usuario = ?", idUsuario).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *postgresSolicitudDesbaNeoRepository) GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error) {
	var solicitudes []entity.SolicitudDesbaneo
	query := r.db.WithContext(ctx).Preload("Usuario").Preload("Moderador")
	if estado != "" {
		query = query.Where("estado = ?", estado)
	}
	err := query.Order("creado_en DESC").Find(&solicitudes).Error
	return solicitudes, err
}

func (r *postgresSolicitudDesbaNeoRepository) GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error) {
	var s entity.SolicitudDesbaneo
	err := r.db.WithContext(ctx).
		Preload("Usuario").
		Preload("Moderador").
		Where("id_solicitud_desbaneo = ?", id).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *postgresSolicitudDesbaNeoRepository) Resolver(ctx context.Context, id, idModerador, estado, respuesta string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Exec(`
		UPDATE solicitud_desbaneos 
		SET estado = ?, respuesta = ?, id_usuario_moderador = ?::varchar, revisado_en = ?
		WHERE id_solicitud_desbaneo = ?`,
		estado, respuesta, idModerador, &now, id,
	).Error
}
