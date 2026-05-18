package persistence

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

type postgresRoleRepository struct {
	db *gorm.DB
}

func NewPostgresRoleRepository(db *gorm.DB) repository.RoleRepository {
	return &postgresRoleRepository{db}
}

func (r *postgresRoleRepository) Create(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *postgresRoleRepository) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	var role entity.Role
	if err := r.db.WithContext(ctx).First(&role, "id_role = ?", id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *postgresRoleRepository) GetBySlug(ctx context.Context, slug string) (*entity.Role, error) {
	var role entity.Role
	if err := r.db.WithContext(ctx).First(&role, "slug = ?", slug).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *postgresRoleRepository) GetByNameLike(ctx context.Context, name string) (*entity.Role, error) {
	var role entity.Role
	searchText := "%" + name + "%"
	if err := r.db.WithContext(ctx).First(&role, "nombre ILIKE ?", searchText).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *postgresRoleRepository) GetAll(ctx context.Context) ([]entity.Role, error) {
	var roles []entity.Role
	if err := r.db.WithContext(ctx).Order("creado_en desc").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *postgresRoleRepository) Update(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Model(role).Updates(role).Error
}

func (r *postgresRoleRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Role{}, "id_role = ?", id).Error
}
