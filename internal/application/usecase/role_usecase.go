package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type RoleUseCase interface {
	Create(ctx context.Context, role *entity.Role) error
	GetByID(ctx context.Context, id string) (*entity.Role, error)
	GetAll(ctx context.Context) ([]entity.Role, error)
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id string) error
}

type roleUseCase struct {
	repo repository.RoleRepository
}

func NewRoleUseCase(repo repository.RoleRepository) RoleUseCase {
	return &roleUseCase{repo}
}

func (uc *roleUseCase) Create(ctx context.Context, role *entity.Role) error {
	id, err := gonanoid.New(10)
	if err != nil {
		return err
	}
	role.IDRole = id
	role.CreadoEn = time.Now()
	role.ActualizadoEn = time.Now()
	return uc.repo.Create(ctx, role)
}

func (uc *roleUseCase) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *roleUseCase) GetAll(ctx context.Context) ([]entity.Role, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *roleUseCase) Update(ctx context.Context, role *entity.Role) error {
	role.ActualizadoEn = time.Now()
	return uc.repo.Update(ctx, role)
}

func (uc *roleUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
