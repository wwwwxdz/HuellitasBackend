	package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/lib/pq"
)

type SolicitudDesbaNeoUseCase interface {
	Crear(ctx context.Context, idUsuario, mensaje string, imagenes []string) (*entity.SolicitudDesbaneo, error)
	GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error)
	GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error)
	GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error)
	Resolver(ctx context.Context, id, idModerador, estado, respuesta string) error
}

type solicitudDesbaNeoUseCase struct {
	repo        repository.SolicitudDesbaNeoRepository
	usuarioRepo repository.UsuarioRepository
}

func NewSolicitudDesbaNeoUseCase(repo repository.SolicitudDesbaNeoRepository, usuarioRepo repository.UsuarioRepository) SolicitudDesbaNeoUseCase {
	return &solicitudDesbaNeoUseCase{repo, usuarioRepo}
}

func (uc *solicitudDesbaNeoUseCase) Crear(ctx context.Context, idUsuario, mensaje string, imagenes []string) (*entity.SolicitudDesbaneo, error) {
	// Verificar que el usuario existe y está baneado
	usuario, err := uc.usuarioRepo.GetByID(ctx, idUsuario)
	if err != nil {
		return nil, errors.New("usuario no encontrado")
	}
	if !usuario.EstaBaneado {
		return nil, errors.New("el usuario no está baneado")
	}

	// Validar mínimo 4 imágenes solo si se enviaron
	if len(imagenes) > 0 && len(imagenes) < 4 {
		return nil, errors.New("debes adjuntar al menos 4 imágenes")
	}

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

func (uc *solicitudDesbaNeoUseCase) GetByUsuario(ctx context.Context, idUsuario string) (*entity.SolicitudDesbaneo, error) {
	return uc.repo.GetByUsuario(ctx, idUsuario)
}

func (uc *solicitudDesbaNeoUseCase) GetAll(ctx context.Context, estado string) ([]entity.SolicitudDesbaneo, error) {
	return uc.repo.GetAll(ctx, estado)
}

func (uc *solicitudDesbaNeoUseCase) GetByID(ctx context.Context, id string) (*entity.SolicitudDesbaneo, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *solicitudDesbaNeoUseCase) Resolver(ctx context.Context, id, idModerador, estado, respuesta string) error {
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

	// Si se acepta, desbanear al usuario automáticamente
	if estado == "aceptado" {
		usuario, err := uc.usuarioRepo.GetByID(ctx, s.IDUsuario)
		if err != nil {
			return nil
		}
		usuario.EstaBaneado = false
		_ = uc.usuarioRepo.Update(ctx, usuario)
	}

	return nil
}
