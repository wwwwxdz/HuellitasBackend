package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type postgresAmistadRepository struct {
	db *gorm.DB
}

func NewPostgresAmistadRepository(db *gorm.DB) repository.AmistadRepository {
	return &postgresAmistadRepository{db: db}
}

func (r *postgresAmistadRepository) Crear(ctx context.Context, a *entity.Amistad) error {
	a.IDAmistad = uuid.New().String()
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *postgresAmistadRepository) GetByID(ctx context.Context, id string) (*entity.Amistad, error) {
	var a entity.Amistad
	err := r.db.WithContext(ctx).
		Preload("Solicitante").
		Preload("Receptor").
		Where("id_amistad = ?", id).
		First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *postgresAmistadRepository) GetEntreDosUsuarios(ctx context.Context, idA, idB string) (*entity.Amistad, error) {
	var a entity.Amistad
	err := r.db.WithContext(ctx).
		Preload("Solicitante").
		Preload("Receptor").
		Where(
			"(id_solicitante = ? AND id_receptor = ?) OR (id_solicitante = ? AND id_receptor = ?)",
			idA, idB, idB, idA,
		).
		First(&a).Error
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *postgresAmistadRepository) GetSolicitudesRecibidas(ctx context.Context, idReceptor string) ([]entity.Amistad, error) {
	var amistades []entity.Amistad
	err := r.db.WithContext(ctx).
		Preload("Solicitante").
		Preload("Receptor").
		Where("id_receptor = ? AND estado = ?", idReceptor, entity.EstadoAmistadPendiente).
		Order("creado_en DESC").
		Find(&amistades).Error
	return amistades, err
}

func (r *postgresAmistadRepository) GetSolicitudesEnviadas(ctx context.Context, idSolicitante string) ([]entity.Amistad, error) {
	var amistades []entity.Amistad
	err := r.db.WithContext(ctx).
		Preload("Solicitante").
		Preload("Receptor").
		Where("id_solicitante = ? AND estado = ?", idSolicitante, entity.EstadoAmistadPendiente).
		Order("creado_en DESC").
		Find(&amistades).Error
	return amistades, err
}

func (r *postgresAmistadRepository) GetAmigos(ctx context.Context, idUsuario string) ([]entity.Amistad, error) {
	var amistades []entity.Amistad
	err := r.db.WithContext(ctx).
		Preload("Solicitante").
		Preload("Receptor").
		Where(
			"(id_solicitante = ? OR id_receptor = ?) AND estado = ?",
			idUsuario, idUsuario, entity.EstadoAmistadAceptada,
		).
		Order("actualizado_en DESC").
		Find(&amistades).Error
	return amistades, err
}

func (r *postgresAmistadRepository) ActualizarEstado(ctx context.Context, id string, estado entity.EstadoAmistad) error {
	return r.db.WithContext(ctx).
		Model(&entity.Amistad{}).
		Where("id_amistad = ?", id).
		Update("estado", estado).Error
}

func (r *postgresAmistadRepository) Eliminar(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Where("id_amistad = ?", id).
		Delete(&entity.Amistad{}).Error
}
