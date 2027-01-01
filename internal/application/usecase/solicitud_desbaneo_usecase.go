	package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type SolicitudDesbaneoUseCase interface {
	Crear(ctx context.Context, idUsuario, mensaje string, imagenes []string) (*entity.SolicitudDesbaneo, error)
	GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error)
	GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error)
	GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error)
	Resolver(ctx context.Context, id, idModerador, estado, respuesta string) error
}

type solicitudDesbaneoUseCase struct {
	repo           repository.SolicitudDesbaneoRepository
	usuarioRepo    repository.UsuarioRepository
	moderacionRepo repository.ModeracionRepository
}

func NewSolicitudDesbaneoUseCase(repo repository.SolicitudDesbaneoRepository, usuarioRepo repository.UsuarioRepository, moderacionRepo repository.ModeracionRepository) SolicitudDesbaneoUseCase {
	return &solicitudDesbaneoUseCase{repo, usuarioRepo, moderacionRepo}
}

func (uc *solicitudDesbaneoUseCase) Crear(ctx context.Context, idUsuario, mensaje string, imagenes []string) (*entity.SolicitudDesbaneo, error) {
	// Verificar que el usuario existe y está baneado
	usuario, err := uc.usuarioRepo.GetForAuth(ctx, idUsuario)
	if err != nil {
		return nil, errors.New("usuario no encontrado")
	}
	if !usuario.EstaBaneado {
		return nil, errors.New("el usuario no está baneado")
	}

	// Las imágenes ahora son opcionales y no requieren un mínimo de 4.


	// Verificar que no haya enviado una solicitud antes (una sola oportunidad)
	existing, _ := uc.repo.GetByUsuario(ctx, idUsuario)
	if existing != nil {
		return nil, errors.New("ya enviaste tu solicitud de desbaneo, no puedes enviar otra")
	}

	s := &entity.SolicitudDesbaneo{
		IDUsuario: idUsuario,
		Mensaje:   mensaje,
		Imagenes:  pq.StringArray(imagenes),
		Estado:    "pendiente",
	}

	if err := uc.repo.Create(ctx, s); err != nil {
		return nil, fmt.Errorf("error al guardar solicitud: %w", err)
	}
	return s, nil
}

func (uc *solicitudDesbaneoUseCase) GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error) {
	return uc.repo.GetByUsuario(ctx, idUsuario)
}

func (uc *solicitudDesbaneoUseCase) GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error) {
	return uc.repo.GetAll(ctx, estado)
}

func (uc *solicitudDesbaneoUseCase) GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *solicitudDesbaneoUseCase) Resolver(ctx context.Context, id, idModerador, estado, respuesta string) error {
	s, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("solicitud no encontrada (id=%s): %w", id, err)
	}
	if s.Estado != "pendiente" {
		return errors.New("esta solicitud ya fue resuelta")
	}

	if err := uc.repo.Resolver(ctx, id, idModerador, estado, respuesta); err != nil {
		return fmt.Errorf("error en repo.Resolver (id=%s, moderador=%s, estado=%s): %w", id, idModerador, estado, err)
	}

	// Si se acepta, desbanear al usuario automáticamente y registrar en auditoría
	if estado == "aceptado" {
		if err := uc.usuarioRepo.UpdateBaneadoStatus(ctx, s.IDUsuario, false, nil); err != nil {
			return fmt.Errorf("error al desbanear usuario (id=%s): %w", s.IDUsuario, err)
		}
		if uc.moderacionRepo != nil {
			razon := "Solicitud de desbaneo aprobada"
			if respuesta != "" {
				razon = fmt.Sprintf("Solicitud de desbaneo aprobada: %s", respuesta)
			}
			_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
				IDModeracion:       uuid.New().String(),
				IDUsuarioModerador: idModerador,
				Accion:             entity.AccionDesbanearUsuario,
				TipoObjetivo:       entity.ObjetivoUsuario,
				IDObjetivo:         s.IDUsuario,
				Razon:              razon,
			})
		}
	}

	return nil
}
