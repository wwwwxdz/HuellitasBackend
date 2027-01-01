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

type postgresOrganizacionRepository struct {
	db *gorm.DB
}

func NewPostgresOrganizacionRepository(db *gorm.DB) repository.OrganizacionRepository {
	return &postgresOrganizacionRepository{db: db}
}

func (r *postgresOrganizacionRepository) CreateWithOwner(ctx context.Context, org *entity.Organizacion, owner *entity.OrganizacionMiembro) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(org).Error; err != nil {
			return err
		}
		owner.IDOrganizacion = org.IDOrganizacion
		if err := tx.Create(owner).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *postgresOrganizacionRepository) GetByID(ctx context.Context, idOrganizacion string) (*entity.Organizacion, error) {
	var org entity.Organizacion
	err := r.db.WithContext(ctx).
		Preload("Creador").
		Where("id_organizacion = ? AND eliminado = 0", idOrganizacion).
		First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

// GetApprovedForMember valida en 1 solo JOIN que la organización exista, esté aprobada y el usuario sea miembro.
func (r *postgresOrganizacionRepository) GetApprovedForMember(ctx context.Context, idOrganizacion, idUsuario string) (*entity.Organizacion, error) {
	type orgWithRole struct {
		entity.Organizacion
		Rol string `gorm:"column:miembro_rol"`
	}
	var row orgWithRole
	err := r.db.WithContext(ctx).
		Table("organizaciones o").
		Select("o.*, om.rol AS miembro_rol").
		Joins("JOIN organizacion_miembros om ON om.id_organizacion = o.id_organizacion").
		Where("o.id_organizacion = ? AND o.estado = ? AND o.eliminado = 0 AND om.id_usuario = ?", idOrganizacion, entity.OrgEstadoAprobado, idUsuario).
		Take(&row).Error
	if err != nil {
		return nil, err
	}
	org := row.Organizacion
	org.MiRol = row.Rol
	return &org, nil
}

func (r *postgresOrganizacionRepository) GetBySlug(ctx context.Context, slug string) (*entity.Organizacion, error) {
	var org entity.Organizacion
	err := r.db.WithContext(ctx).
		Where("slug = ? AND eliminado = 0", slug).
		First(&org).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *postgresOrganizacionRepository) ExistsSlug(ctx context.Context, slug string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&entity.Organizacion{}).
		Where("slug = ?", slug).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *postgresOrganizacionRepository) CountPendientesByUsuario(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Organizacion{}).
		Where("id_usuario_creador = ? AND estado = ? AND eliminado = 0", idUsuario, entity.OrgEstadoPendiente).
		Count(&count).Error
	return count, err
}

func (r *postgresOrganizacionRepository) CountActivasByUsuario(ctx context.Context, idUsuario string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Organizacion{}).
		Where("id_usuario_creador = ? AND estado IN ? AND eliminado = 0", idUsuario, []string{entity.OrgEstadoPendiente, entity.OrgEstadoAprobado}).
		Count(&count).Error
	return count, err
}

func (r *postgresOrganizacionRepository) ListByUsuario(ctx context.Context, idUsuario string) ([]entity.Organizacion, error) {
	type orgWithRole struct {
		entity.Organizacion
		Rol string `gorm:"column:miembro_rol"`
	}
	var rows []orgWithRole
	err := r.db.WithContext(ctx).
		Table("organizaciones o").
		Select("o.*, om.rol AS miembro_rol").
		Joins("JOIN organizacion_miembros om ON om.id_organizacion = o.id_organizacion").
		Where("om.id_usuario = ? AND o.eliminado = 0", idUsuario).
		Order("o.creado_en DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]entity.Organizacion, len(rows))
	for i := range rows {
		org := rows[i].Organizacion
		org.MiRol = rows[i].Rol
		result[i] = org
	}
	return result, nil
}

func (r *postgresOrganizacionRepository) ListPublicas(ctx context.Context, filter repository.OrganizacionPublicFilter) ([]entity.Organizacion, int64, error) {
	q := r.db.WithContext(ctx).
		Model(&entity.Organizacion{}).
		Where("estado = ? AND eliminado = 0", entity.OrgEstadoAprobado)

	if tipo := strings.TrimSpace(strings.ToLower(filter.Tipo)); tipo != "" {
		q = q.Where("tipo = ?", tipo)
	}

	if ubicacion := strings.TrimSpace(filter.Ubicacion); ubicacion != "" {
		pattern := "%" + ubicacion + "%"
		q = q.Where(`
			translate(lower(ubicacion_texto), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(departamento), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(provincia), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(distrito), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
			OR translate(lower(nombre), 'áéíóúüñ', 'aeiouun') LIKE translate(lower(?), 'áéíóúüñ', 'aeiouun')
		`, pattern, pattern, pattern, pattern, pattern)
	}

	if filter.Lat != nil && filter.Lng != nil && filter.RadioKm != nil && *filter.RadioKm > 0 {
		radioMeters := (*filter.RadioKm) * 1000
		q = q.Where(
			"ubicacion IS NOT NULL AND ST_DWithin(ubicacion, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)",
			*filter.Lng, *filter.Lat, radioMeters,
		)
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

	var list []entity.Organizacion
	if err := q.Order("verificada DESC, creado_en DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postgresOrganizacionRepository) ListAdmin(ctx context.Context, estado string, page, limit int) ([]entity.Organizacion, int64, error) {
	q := r.db.WithContext(ctx).
		Model(&entity.Organizacion{}).
		Where("eliminado = 0")

	if e := strings.TrimSpace(strings.ToLower(estado)); e != "" {
		q = q.Where("estado = ?", e)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	var list []entity.Organizacion
	if err := q.Preload("Creador").Order("creado_en DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *postgresOrganizacionRepository) Update(ctx context.Context, org *entity.Organizacion) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Save(org).Error
}

func (r *postgresOrganizacionRepository) GetMiembro(ctx context.Context, idOrganizacion, idUsuario string) (*entity.OrganizacionMiembro, error) {
	var m entity.OrganizacionMiembro
	err := r.db.WithContext(ctx).
		Where("id_organizacion = ? AND id_usuario = ?", idOrganizacion, idUsuario).
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *postgresOrganizacionRepository) ListMiembros(ctx context.Context, idOrganizacion string) ([]entity.OrganizacionMiembro, error) {
	var list []entity.OrganizacionMiembro
	err := r.db.WithContext(ctx).
		Preload("Usuario").
		Where("id_organizacion = ?", idOrganizacion).
		Order("creado_en ASC").
		Find(&list).Error
	return list, err
}

func (r *postgresOrganizacionRepository) UpsertMiembro(ctx context.Context, miembro *entity.OrganizacionMiembro) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id_organizacion"}, {Name: "id_usuario"}},
			DoUpdates: clause.AssignmentColumns([]string{"rol"}),
		}).
		Create(miembro).Error
}

func (r *postgresOrganizacionRepository) RemoveMiembro(ctx context.Context, idOrganizacion, idUsuario string) error {
	res := r.db.WithContext(ctx).
		Where("id_organizacion = ? AND id_usuario = ?", idOrganizacion, idUsuario).
		Delete(&entity.OrganizacionMiembro{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *postgresOrganizacionRepository) TransferirPropiedadTx(ctx context.Context, idOrganizacion, idOwnerActual, idNuevoOwner string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.Organizacion{}).
			Where("id_organizacion = ? AND eliminado = 0", idOrganizacion).
			Update("id_usuario_creador", idNuevoOwner).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.OrganizacionMiembro{}).
			Where("id_organizacion = ? AND id_usuario = ?", idOrganizacion, idNuevoOwner).
			Update("rol", entity.OrgRolOwner).Error; err != nil {
			return err
		}
		if err := tx.Model(&entity.OrganizacionMiembro{}).
			Where("id_organizacion = ? AND id_usuario = ?", idOrganizacion, idOwnerActual).
			Update("rol", entity.OrgRolAdmin).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *postgresOrganizacionRepository) CreateInvitacion(ctx context.Context, inv *entity.OrganizacionInvitacion) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(inv).Error
}

func (r *postgresOrganizacionRepository) GetInvitacionByID(ctx context.Context, idInvitacion string) (*entity.OrganizacionInvitacion, error) {
	var inv entity.OrganizacionInvitacion
	err := r.db.WithContext(ctx).
		Preload("Organizacion").
		Preload("Usuario").
		Preload("InvitadoPorUsuario").
		Where("id_invitacion = ?", idInvitacion).
		First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *postgresOrganizacionRepository) GetInvitacionPendiente(ctx context.Context, idOrganizacion, idUsuario string) (*entity.OrganizacionInvitacion, error) {
	var inv entity.OrganizacionInvitacion
	err := r.db.WithContext(ctx).
		Where("id_organizacion = ? AND id_usuario = ? AND estado = ?", idOrganizacion, idUsuario, entity.OrgInvitacionPendiente).
		First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *postgresOrganizacionRepository) ListInvitacionesByOrganizacion(ctx context.Context, idOrganizacion string) ([]entity.OrganizacionInvitacion, error) {
	var list []entity.OrganizacionInvitacion
	err := r.db.WithContext(ctx).
		Preload("Usuario").
		Preload("InvitadoPorUsuario").
		Where("id_organizacion = ? AND estado = ?", idOrganizacion, entity.OrgInvitacionPendiente).
		Order("creado_en DESC").
		Find(&list).Error
	return list, err
}

func (r *postgresOrganizacionRepository) ListInvitacionesPendientesByUsuario(ctx context.Context, idUsuario string) ([]entity.OrganizacionInvitacion, error) {
	var list []entity.OrganizacionInvitacion
	err := r.db.WithContext(ctx).
		Preload("Organizacion").
		Preload("InvitadoPorUsuario").
		Where("id_usuario = ? AND estado = ?", idUsuario, entity.OrgInvitacionPendiente).
		Order("creado_en DESC").
		Find(&list).Error
	return list, err
}

func (r *postgresOrganizacionRepository) UpdateInvitacionEstado(ctx context.Context, idInvitacion, estado string) error {
	now := time.Now()
	res := r.db.WithContext(ctx).
		Model(&entity.OrganizacionInvitacion{}).
		Where("id_invitacion = ?", idInvitacion).
		Updates(map[string]any{
			"estado":        estado,
			"respondido_en": now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *postgresOrganizacionRepository) AceptarInvitacionTx(ctx context.Context, inv *entity.OrganizacionInvitacion, miembro *entity.OrganizacionMiembro) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		res := tx.Model(&entity.OrganizacionInvitacion{}).
			Where("id_invitacion = ? AND estado = ?", inv.IDInvitacion, entity.OrgInvitacionPendiente).
			Updates(map[string]any{
				"estado":        entity.OrgInvitacionAceptada,
				"respondido_en": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id_organizacion"}, {Name: "id_usuario"}},
			DoUpdates: clause.AssignmentColumns([]string{"rol"}),
		}).Omit(clause.Associations).Create(miembro).Error; err != nil {
			return err
		}
		inv.Estado = entity.OrgInvitacionAceptada
		inv.RespondidoEn = &now
		return nil
	})
}
