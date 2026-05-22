package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"gorm.io/gorm"
)

type postgresModeracionRepository struct {
	db *gorm.DB
}

func NewPostgresModeracionRepository(db *gorm.DB) repository.ModeracionRepository {
	return &postgresModeracionRepository{db: db}
}

func (r *postgresModeracionRepository) Create(ctx context.Context, registro *entity.RegistroModeracion) error {
	return r.db.WithContext(ctx).Create(registro).Error
}

func (r *postgresModeracionRepository) GetByID(ctx context.Context, id string) (*entity.RegistroModeracion, error) {
	var registro entity.RegistroModeracion
	err := r.db.WithContext(ctx).
		Preload("Moderador").
		Preload("Revertidor").
		First(&registro, "id_moderacion = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &registro, nil
}

func (r *postgresModeracionRepository) GetAll(ctx context.Context, filtros repository.ModeracionFiltros) ([]entity.RegistroModeracion, int64, error) {
	var registros []entity.RegistroModeracion
	var total int64

	limit := filtros.Limit
	if limit <= 0 {
		limit = 20
	}
	page := filtros.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.RegistroModeracion{})

	if filtros.IDModerador != "" {
		query = query.Where("id_usuario_moderador = ?", filtros.IDModerador)
	}
	if filtros.Accion != "" {
		query = query.Where("accion = ?", filtros.Accion)
	}
	if filtros.TipoObjetivo != "" {
		query = query.Where("tipo_objetivo = ?", filtros.TipoObjetivo)
	}
	if filtros.Revertido != nil {
		query = query.Where("revertido = ?", *filtros.Revertido)
	}
	if filtros.Search != "" {
		query = query.Where("razon ILIKE ? OR accion ILIKE ? OR tipo_objetivo ILIKE ?", "%"+filtros.Search+"%", "%"+filtros.Search+"%", "%"+filtros.Search+"%")
	}
	if filtros.FechaInicio != nil {
		query = query.Where("creado_en >= ?", filtros.FechaInicio)
	}
	if filtros.FechaFin != nil {
		query = query.Where("creado_en <= ?", filtros.FechaFin)
	}

	query.Count(&total)

	err := query.
		Preload("Moderador").
		Preload("Revertidor").
		Order("creado_en DESC").
		Limit(limit).
		Offset(offset).
		Find(&registros).Error

	return registros, total, err
}

func (r *postgresModeracionRepository) Revertir(ctx context.Context, id string, idRevertidor string) error {
	ahora := time.Now()
	return r.db.WithContext(ctx).Model(&entity.RegistroModeracion{}).
		Where("id_moderacion = ? AND revertido = false", id).
		Updates(map[string]interface{}{
			"revertido":             true,
			"id_usuario_revertidor": idRevertidor,
			"revertido_en":          ahora,
		}).Error
}

func (r *postgresModeracionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.RegistroModeracion{}, "id_moderacion = ?", id).Error
}

