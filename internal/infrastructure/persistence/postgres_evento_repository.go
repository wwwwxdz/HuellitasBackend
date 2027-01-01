package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresEventoRepository struct {
	db *gorm.DB
}

func NewPostgresEventoRepository(db *gorm.DB) repository.EventoRepository {
	return &postgresEventoRepository{db: db}
}

func preloadOrgResumen(tx *gorm.DB) *gorm.DB {
	return tx.Select("id_organizacion", "nombre", "slug", "tipo", "logo_url", "verificada", "ubicacion_texto", "estado")
}

func (r *postgresEventoRepository) Create(ctx context.Context, evento *entity.EventoOrganizacion) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(evento).Error
}

func (r *postgresEventoRepository) CreateWithHistorial(ctx context.Context, evento *entity.EventoOrganizacion, historial *entity.HistorialEventoOrganizacion) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(evento).Error; err != nil {
			return err
		}
		if historial != nil {
			if err := tx.Omit(clause.Associations).Create(historial).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresEventoRepository) GetByID(ctx context.Context, idEvento string) (*entity.EventoOrganizacion, error) {
	var ev entity.EventoOrganizacion
	err := r.db.WithContext(ctx).
		Preload("Organizacion", preloadOrgResumen).
		Where("id_evento = ? AND eliminado = 0", idEvento).
		First(&ev).Error
	if err != nil {
		return nil, err
	}
	return &ev, nil
}

func (r *postgresEventoRepository) GetByIDIncludingDeleted(ctx context.Context, idEvento string) (*entity.EventoOrganizacion, error) {
	var ev entity.EventoOrganizacion
	err := r.db.WithContext(ctx).
		Preload("Organizacion", preloadOrgResumen).
		Where("id_evento = ?", idEvento).
		First(&ev).Error
	if err != nil {
		return nil, err
	}
	return &ev, nil
}

func (r *postgresEventoRepository) List(ctx context.Context, filter repository.EventoFilter) ([]entity.EventoOrganizacion, int64, error) {
	q := r.db.WithContext(ctx).
		Model(&entity.EventoOrganizacion{}).
		Joins("JOIN organizaciones o ON o.id_organizacion = eventos_organizacion.id_organizacion").
		Where("eventos_organizacion.eliminado = 0 AND o.eliminado = 0")

	estadosPublicos := []string{entity.EventoEstadoPublicado}
	if !filter.SoloProximos {
		estadosPublicos = append(estadosPublicos, entity.EventoEstadoFinalizado)
	}

	if orgID := strings.TrimSpace(filter.IDOrganizacion); orgID != "" {
		q = q.Where("eventos_organizacion.id_organizacion = ?", orgID)
		if !filter.IncluirTodos {
			q = q.Where("eventos_organizacion.estado IN ? AND o.estado = ?", estadosPublicos, entity.OrgEstadoAprobado)
		}
	} else {
		q = q.Where("eventos_organizacion.estado IN ? AND o.estado = ?", estadosPublicos, entity.OrgEstadoAprobado)
	}

	if tipo := strings.TrimSpace(strings.ToLower(filter.Tipo)); tipo != "" {
		q = q.Where("eventos_organizacion.tipo = ?", tipo)
	}

	if ubicacion := strings.TrimSpace(filter.Ubicacion); ubicacion != "" {
		pattern := "%" + ubicacion + "%"
		q = q.Where(`
			translate(lower(eventos_organizacion.departamento), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(eventos_organizacion.distrito), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(eventos_organizacion.direccion), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(eventos_organizacion.titulo), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(o.nombre), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(o.ubicacion_texto), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
		`, pattern, pattern, pattern, pattern, pattern, pattern)
	}

	if filter.SoloProximos {
		cutoff := time.Now().Add(-12 * time.Hour)
		q = q.Where("COALESCE(eventos_organizacion.fecha_fin, eventos_organizacion.fecha_inicio) >= ?", cutoff)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	orderClause := "eventos_organizacion.fecha_inicio ASC, eventos_organizacion.creado_en DESC"
	if !filter.SoloProximos {
		orderClause = "CASE WHEN eventos_organizacion.estado = 'publicado' THEN 0 ELSE 1 END ASC, eventos_organizacion.fecha_inicio DESC, eventos_organizacion.creado_en DESC"
	}

	var list []entity.EventoOrganizacion
	if err := q.
		Preload("Organizacion", preloadOrgResumen).
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *postgresEventoRepository) ListAdmin(ctx context.Context, filter repository.EventoAdminFilter) ([]entity.EventoOrganizacion, int64, error) {
	q := r.db.WithContext(ctx).
		Model(&entity.EventoOrganizacion{}).
		Joins("JOIN organizaciones o ON o.id_organizacion = eventos_organizacion.id_organizacion")

	estado := strings.TrimSpace(strings.ToLower(filter.Estado))
	if estado == "eliminado" {
		q = q.Where("eventos_organizacion.eliminado = 1")
	} else {
		if !filter.IncluirEliminados {
			q = q.Where("eventos_organizacion.eliminado = 0")
		}
		if estado != "" {
			q = q.Where("eventos_organizacion.estado = ?", estado)
		}
	}

	if tipo := strings.TrimSpace(strings.ToLower(filter.Tipo)); tipo != "" {
		q = q.Where("eventos_organizacion.tipo = ?", tipo)
	}

	if busqueda := strings.TrimSpace(filter.Busqueda); busqueda != "" {
		pattern := "%" + busqueda + "%"
		q = q.Where(`
			translate(lower(eventos_organizacion.titulo), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(eventos_organizacion.distrito), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(o.nombre), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
		`, pattern, pattern, pattern)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 50 {
		limit = 30
	}
	offset := (page - 1) * limit

	var list []entity.EventoOrganizacion
	if err := q.
		Preload("Organizacion", preloadOrgResumen).
		Order("eventos_organizacion.creado_en DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *postgresEventoRepository) Update(ctx context.Context, evento *entity.EventoOrganizacion) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Save(evento).Error
}

func (r *postgresEventoRepository) UpdateWithHistorial(ctx context.Context, evento *entity.EventoOrganizacion, historial *entity.HistorialEventoOrganizacion) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Save(evento).Error; err != nil {
			return err
		}
		if historial != nil {
			if err := tx.Omit(clause.Associations).Create(historial).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresEventoRepository) SoftDelete(ctx context.Context, idEvento string) error {
	res := r.db.WithContext(ctx).
		Model(&entity.EventoOrganizacion{}).
		Where("id_evento = ? AND eliminado = 0", idEvento).
		Update("eliminado", 1)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *postgresEventoRepository) SoftDeleteWithHistorial(ctx context.Context, idEvento string, historial *entity.HistorialEventoOrganizacion) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&entity.EventoOrganizacion{}).
			Where("id_evento = ? AND eliminado = 0", idEvento).
			Update("eliminado", 1)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if historial != nil {
			if err := tx.Omit(clause.Associations).Create(historial).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresEventoRepository) CreateHistorial(ctx context.Context, item *entity.HistorialEventoOrganizacion) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(item).Error
}

func (r *postgresEventoRepository) ListHistorial(ctx context.Context, idEvento string) ([]entity.HistorialEventoOrganizacion, error) {
	var list []entity.HistorialEventoOrganizacion
	err := r.db.WithContext(ctx).
		Preload("Usuario", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id_usuario", "nombre", "foto_perfil")
		}).
		Where("id_evento = ?", idEvento).
		Order("creado_en DESC").
		Find(&list).Error
	return list, err
}
