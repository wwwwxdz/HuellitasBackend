package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type ReporteMascotaUseCase interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	GetAll(ctx context.Context) ([]entity.ReporteMascota, error)
	GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota) error
	Delete(ctx context.Context, id string) error
}

type reporteMascotaUseCase struct {
	repo repository.ReporteMascotaRepository
}

func NewReporteMascotaUseCase(repo repository.ReporteMascotaRepository) ReporteMascotaUseCase {
	return &reporteMascotaUseCase{repo: repo}
}

func (uc *reporteMascotaUseCase) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	id, err := gonanoid.New(10)
	if err != nil {
		return err
	}
	reporte.IDReporteMascota = id
	return uc.repo.Create(ctx, reporte)
}

func (uc *reporteMascotaUseCase) GetAll(ctx context.Context) ([]entity.ReporteMascota, error) {
	return uc.repo.FindAll(ctx)
}

func (uc *reporteMascotaUseCase) GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *reporteMascotaUseCase) Update(ctx context.Context, reporte *entity.ReporteMascota) error {
	return uc.repo.Update(ctx, reporte)
}

func (uc *reporteMascotaUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
