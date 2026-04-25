package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type DenunciaUseCase interface {
	Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error)
	GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error)
	GetByID(ctx context.Context, id string) (*entity.Denuncia, error)
	UpdateEstado(ctx context.Context, id string, estado string) error
}

type CrearDenunciaInput struct {
	TipoObjetivo string
	IDObjetivo   string
	Motivo       string
	Descripcion  string
}

type denunciaUseCase struct {
	repo           repository.DenunciaRepository
	usuarioRepo    repository.UsuarioRepository
	reporteRepo    repository.ReporteMascotaRepository
	comentarioRepo repository.ComentarioRepository
}

func NewDenunciaUseCase(
	repo repository.DenunciaRepository,
	usuarioRepo repository.UsuarioRepository,
	reporteRepo repository.ReporteMascotaRepository,
	comentarioRepo repository.ComentarioRepository,
) DenunciaUseCase {
	return &denunciaUseCase{
		repo:           repo,
		usuarioRepo:    usuarioRepo,
		reporteRepo:    reporteRepo,
		comentarioRepo: comentarioRepo,
	}
}

func (uc *denunciaUseCase) Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error) {
	// Evitar denuncias duplicadas del mismo usuario sobre el mismo objetivo
	existe, err := uc.repo.ExisteDenuncia(ctx, idDenunciante, req.TipoObjetivo, req.IDObjetivo)
	if err != nil {
		return nil, err
	}
	if existe {
		return nil, errors.New("ya has denunciado este contenido anteriormente")
	}

	id, err := gonanoid.New(10)
	if err != nil {
		return nil, err
	}

	denuncia := &entity.Denuncia{
		IDDenuncia:    id,
		IDDenunciante: idDenunciante,
		TipoObjetivo:  req.TipoObjetivo,
		IDObjetivo:    req.IDObjetivo,
		Motivo:        req.Motivo,
		Descripcion:   req.Descripcion,
		Estado:        entity.DenunciaPendiente,
	}

	if err := uc.repo.Create(ctx, denuncia); err != nil {
		return nil, err
	}

	// Recargar con relaciones
	return uc.repo.GetByID(ctx, id)
}

func (uc *denunciaUseCase) GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error) {
	denuncias, total, err := uc.repo.GetAll(ctx, filtros)
	if err != nil {
		return nil, 0, err
	}

	for i := range denuncias {
		uc.enriquecerDenuncia(ctx, &denuncias[i])
	}

	return denuncias, total, nil
}

func (uc *denunciaUseCase) GetByID(ctx context.Context, id string) (*entity.Denuncia, error) {
	denuncia, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	uc.enriquecerDenuncia(ctx, denuncia)
	return denuncia, nil
}

func (uc *denunciaUseCase) UpdateEstado(ctx context.Context, id string, estado string) error {
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("denuncia no encontrada")
	}
	return uc.repo.UpdateEstado(ctx, id, estado)
}

func (uc *denunciaUseCase) enriquecerDenuncia(ctx context.Context, d *entity.Denuncia) {
	switch d.TipoObjetivo {
	case entity.DenunciaObjetivoPerfil:
		u, err := uc.usuarioRepo.GetByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = u.Nombre
			d.ObjetivoImagen = u.FotoPerfil
		}
	case entity.DenunciaObjetivoReporte:
		r, err := uc.reporteRepo.FindByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = r.Nombre
			if len(r.Imagenes) > 0 {
				d.ObjetivoImagen = r.Imagenes[0].URL
			}
		}
	case entity.DenunciaObjetivoComentario:
		c, err := uc.comentarioRepo.FindByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = "Comentario de " + c.Usuario.Nombre
			d.ObjetivoImagen = c.Usuario.FotoPerfil
		}
	}
}
