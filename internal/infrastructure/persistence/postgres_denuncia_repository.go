package persistence

import (
	"context"

	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/lib/pq"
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

// EnriquecerBatch resuelve objetivo_nombre/imagen/usuario en 1 solo viaje usando fn_enriquecer_denuncias.
func (r *postgresDenunciaRepository) EnriquecerBatch(ctx context.Context, denuncias []entity.Denuncia) error {
	if len(denuncias) == 0 {
		return nil
	}

	ids := make([]string, len(denuncias))
	for i := range denuncias {
		ids[i] = denuncias[i].IDDenuncia
	}

	type enrichedRow struct {
		IDDenuncia            string  `gorm:"column:id_denuncia"`
		ObjetivoNombre        string  `gorm:"column:objetivo_nombre"`
		ObjetivoImagen        string  `gorm:"column:objetivo_imagen"`
		ObjetivoUsuarioID     *string `gorm:"column:objetivo_usuario_id"`
		ObjetivoUsuarioNombre string  `gorm:"column:objetivo_usuario_nombre"`
	}

	var rows []enrichedRow
	if err := r.db.WithContext(ctx).Raw(
		"SELECT * FROM fn_enriquecer_denuncias(?)",
		pq.Array(ids),
	).Scan(&rows).Error; err != nil {
		return err
	}

	byID := make(map[string]enrichedRow, len(rows))
	for _, row := range rows {
		byID[row.IDDenuncia] = row
	}

	for i := range denuncias {
		row, ok := byID[denuncias[i].IDDenuncia]
		if !ok {
			continue
		}
		denuncias[i].ObjetivoNombre = row.ObjetivoNombre
		denuncias[i].ObjetivoImagen = row.ObjetivoImagen
		if row.ObjetivoUsuarioID != nil {
			denuncias[i].ObjetivoUsuarioID = *row.ObjetivoUsuarioID
		}
		denuncias[i].ObjetivoUsuarioNombre = row.ObjetivoUsuarioNombre
	}
	return nil
}
