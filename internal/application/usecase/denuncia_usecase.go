package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)


type DenunciaUseCase interface {
	Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error)
	GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error)
	GetByID(ctx context.Context, id string) (*entity.Denuncia, error)
	UpdateEstado(ctx context.Context, id string, idModerador string, estado string) error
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
	chatRepo       repository.ChatRepository
	notifUC        NotificacionUseCase
	moderacionRepo repository.ModeracionRepository
}

func NewDenunciaUseCase(
	repo repository.DenunciaRepository,
	usuarioRepo repository.UsuarioRepository,
	reporteRepo repository.ReporteMascotaRepository,
	comentarioRepo repository.ComentarioRepository,
	chatRepo repository.ChatRepository,
	notifUC NotificacionUseCase,
	moderacionRepo repository.ModeracionRepository,
) DenunciaUseCase {
	return &denunciaUseCase{
		repo:           repo,
		usuarioRepo:    usuarioRepo,
		reporteRepo:    reporteRepo,
		comentarioRepo: comentarioRepo,
		chatRepo:       chatRepo,
		notifUC:        notifUC,
		moderacionRepo: moderacionRepo,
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

	// La DB genera el IDDenuncia automáticamente con gen_random_uuid()
	denuncia := &entity.Denuncia{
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

	// Recargar con relaciones usando el ID asignado por la DB
	return uc.repo.GetByID(ctx, denuncia.IDDenuncia)
}

func (uc *denunciaUseCase) GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error) {
	denuncias, total, err := uc.repo.GetAll(ctx, filtros)
	if err != nil {
		return nil, 0, err
	}

	_ = uc.repo.EnriquecerBatch(ctx, denuncias)
	return denuncias, total, nil
}

func (uc *denunciaUseCase) GetByID(ctx context.Context, id string) (*entity.Denuncia, error) {
	denuncia, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	slice := []entity.Denuncia{*denuncia}
	if errEnr := uc.repo.EnriquecerBatch(ctx, slice); errEnr == nil {
		*denuncia = slice[0]
	}
	return denuncia, nil
}

func (uc *denunciaUseCase) UpdateEstado(ctx context.Context, id string, idModerador string, estado string) error {
	d, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("denuncia no encontrada")
	}
	
	if err := uc.repo.UpdateEstado(ctx, id, estado); err != nil {
		return err
	}

	// Registrar en auditoría cuando se marca como revisada o descartada (castigada ya se registra vía moderación)
	if uc.moderacionRepo != nil && idModerador != "" && (estado == entity.DenunciaRevisada || estado == entity.DenunciaDescartada) {
		accion := entity.AccionRevisarDenuncia
		if estado == entity.DenunciaDescartada {
			accion = entity.AccionDescartarDenuncia
		}
		tipoObj := d.TipoObjetivo
		if tipoObj == entity.DenunciaObjetivoPerfil {
			tipoObj = entity.ObjetivoUsuario
		}
		_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
			IDModeracion:       uuid.New().String(),
			IDUsuarioModerador: idModerador,
			Accion:             accion,
			TipoObjetivo:       tipoObj,
			IDObjetivo:         d.IDObjetivo,
			Razon:              fmt.Sprintf("Denuncia %s (%s)", estado, d.Motivo),
		})
	}

	// Si se marca como revisada, notificar al denunciante
	if estado == entity.DenunciaRevisada {
		slice := []entity.Denuncia{*d}
		if errEnr := uc.repo.EnriquecerBatch(ctx, slice); errEnr == nil {
			*d = slice[0]
		}
		nombreDenunciado := d.ObjetivoUsuarioNombre
		if nombreDenunciado == "" {
			nombreDenunciado = "el usuario reportado"
		}
		
		mensaje := fmt.Sprintf("Tu reporte hacia %s ha sido revisado por nuestro equipo de moderación.", nombreDenunciado)
		
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   d.IDDenunciante,
			IDActor:     "",
			Tipo:        entity.NotifTipoModeracion,
			Mensaje:     mensaje,
			EntidadTipo: entity.NotifEntidadDenuncia,
			IDEntidad:   d.IDDenuncia,
		})
	}

	return nil
}
