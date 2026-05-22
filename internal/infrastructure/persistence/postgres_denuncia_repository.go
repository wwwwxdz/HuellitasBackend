package persistence

import (
	"context"

	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresDenunciaRepository struct {
	db *gorm.DB
}

func NewPostgresDenunciaRepository(db *gorm.DB) repository.DenunciaRepository {
	return &postgresDenunciaRepository{db: db}
}

func (r *postgresDenunciaRepository) Create(ctx context.Context, denuncia *entity.Denuncia) error {
	return r.db.WithContext(ctx).Create(denuncia).Error
}

func (r *postgresDenunciaRepository) GetByID(ctx context.Context, id string) (*entity.Denuncia, error) {
	var denuncia entity.Denuncia
	err := r.db.WithContext(ctx).
		Preload("Denunciante").
		First(&denuncia, "id_denuncia = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &denuncia, nil
}

func (r *postgresDenunciaRepository) GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error) {
	var denuncias []entity.Denuncia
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

	query := r.db.WithContext(ctx).Model(&entity.Denuncia{})

	if filtros.TipoObjetivo != "" {
		query = query.Where("tipo_objetivo = ?", filtros.TipoObjetivo)
	}
	if filtros.IDObjetivo != "" {
		query = query.Where("id_objetivo = ?", filtros.IDObjetivo)
	}
	if filtros.Estado != "" {
		if filtros.Estado == "pendiente" {
			query = query.Where("estado IN ?", []string{"pendiente", "castigada"})
		} else {
			query = query.Where("estado = ?", filtros.Estado)
		}
	}
	if filtros.IDDenunciante != "" {
		query = query.Where("id_denunciante = ?", filtros.IDDenunciante)
	}
	if filtros.Search != "" {
		query = query.Where("motivo ILIKE ? OR descripcion ILIKE ?", "%"+filtros.Search+"%", "%"+filtros.Search+"%")
	}
	if filtros.FechaInicio != nil {
		query = query.Where("creado_en >= ?", filtros.FechaInicio)
	}
	if filtros.FechaFin != nil {
		query = query.Where("creado_en <= ?", filtros.FechaFin)
	}

	query.Count(&total)

	err := query.
		Preload("Denunciante").
		Order("creado_en DESC").
		Limit(limit).
		Offset(offset).
		Find(&denuncias).Error

	return denuncias, total, err
}

func (r *postgresDenunciaRepository) ExisteDenuncia(ctx context.Context, idDenunciante, tipoObjetivo, idObjetivo string) (bool, error) {
	var existe bool
	err := r.db.WithContext(ctx).
		Raw("SELECT fn_existe_denuncia_reciente(?, ?, ?)", idDenunciante, tipoObjetivo, idObjetivo).
		Scan(&existe).Error
	return existe, err
}

func (r *postgresDenunciaRepository) UpdateEstado(ctx context.Context, id string, estado string) error {
	return r.db.WithContext(ctx).Model(&entity.Denuncia{}).
		Where("id_denuncia = ?", id).
		Update("estado", estado).Error
}
