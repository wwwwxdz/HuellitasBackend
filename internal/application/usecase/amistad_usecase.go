package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

type AmistadUseCase interface {
	EnviarSolicitud(ctx context.Context, idSolicitante, idReceptor string) (*entity.Amistad, error)
	Aceptar(ctx context.Context, idAmistad, idUsuario string) (*entity.Amistad, error)
	Rechazar(ctx context.Context, idAmistad, idUsuario string) (*entity.Amistad, error)
	Eliminar(ctx context.Context, idAmistad, idUsuario string) error
	GetSolicitudesRecibidas(ctx context.Context, idUsuario string) ([]entity.Amistad, error)
	GetSolicitudesEnviadas(ctx context.Context, idUsuario string) ([]entity.Amistad, error)
	GetAmigos(ctx context.Context, idUsuario string) ([]entity.Amistad, error)
	GetEstadoConUsuario(ctx context.Context, idUsuarioA, idUsuarioB string) (*entity.Amistad, error)
}

type amistadUseCase struct {
	repo        repository.AmistadRepository
	usuarioRepo repository.UsuarioRepository
}

func NewAmistadUseCase(repo repository.AmistadRepository, usuarioRepo repository.UsuarioRepository) AmistadUseCase {
	return &amistadUseCase{repo: repo, usuarioRepo: usuarioRepo}
}

func (uc *amistadUseCase) EnviarSolicitud(ctx context.Context, idSolicitante, idReceptor string) (*entity.Amistad, error) {
	if idSolicitante == idReceptor {
		return nil, errors.New("no puedes enviarte una solicitud a ti mismo")
	}
	if _, err := uc.usuarioRepo.GetBasicByID(ctx, idReceptor); err != nil {
		return nil, errors.New("el usuario receptor no existe")
	}
	existente, _ := uc.repo.GetEntreDosUsuarios(ctx, idSolicitante, idReceptor)
	if existente != nil {
		switch existente.Estado {
		case entity.EstadoAmistadPendiente:
			return nil, errors.New("ya existe una solicitud pendiente entre estos usuarios")
		case entity.EstadoAmistadAceptada:
			return nil, errors.New("ya son amigos")
		case entity.EstadoAmistadRechazada:
			_ = uc.repo.Eliminar(ctx, existente.IDAmistad)
		}
	}
	amistad := &entity.Amistad{
		IDSolicitante: idSolicitante,
		IDReceptor:    idReceptor,
		Estado:        entity.EstadoAmistadPendiente,
	}
	if err := uc.repo.Crear(ctx, amistad); err != nil {
		return nil, err
	}
	return uc.repo.GetByID(ctx, amistad.IDAmistad)
}

func (uc *amistadUseCase) Aceptar(ctx context.Context, idAmistad, idUsuario string) (*entity.Amistad, error) {
	amistad, err := uc.repo.GetByID(ctx, idAmistad)
	if err != nil {
		return nil, errors.New("solicitud no encontrada")
	}
	if amistad.IDReceptor != idUsuario {
		return nil, errors.New("solo el receptor puede aceptar la solicitud")
	}
	if amistad.Estado != entity.EstadoAmistadPendiente {
		return nil, errors.New("la solicitud ya fue respondida")
	}
	if err := uc.repo.ActualizarEstado(ctx, idAmistad, entity.EstadoAmistadAceptada); err != nil {
		return nil, err
	}
	return uc.repo.GetByID(ctx, idAmistad)
}

func (uc *amistadUseCase) Rechazar(ctx context.Context, idAmistad, idUsuario string) (*entity.Amistad, error) {
	amistad, err := uc.repo.GetByID(ctx, idAmistad)
	if err != nil {
		return nil, errors.New("solicitud no encontrada")
	}
	if amistad.IDReceptor != idUsuario {
		return nil, errors.New("solo el receptor puede rechazar la solicitud")
	}
	if amistad.Estado != entity.EstadoAmistadPendiente {
		return nil, errors.New("la solicitud ya fue respondida")
	}
	if err := uc.repo.ActualizarEstado(ctx, idAmistad, entity.EstadoAmistadRechazada); err != nil {
		return nil, err
	}
	return uc.repo.GetByID(ctx, idAmistad)
}

func (uc *amistadUseCase) Eliminar(ctx context.Context, idAmistad, idUsuario string) error {
	amistad, err := uc.repo.GetByID(ctx, idAmistad)
	if err != nil {
		return errors.New("amistad no encontrada")
	}
	if amistad.IDSolicitante != idUsuario && amistad.IDReceptor != idUsuario {
		return errors.New("no tienes permiso para eliminar esta amistad")
	}
	return uc.repo.Eliminar(ctx, idAmistad)
}

func (uc *amistadUseCase) GetSolicitudesRecibidas(ctx context.Context, idUsuario string) ([]entity.Amistad, error) {
	return uc.repo.GetSolicitudesRecibidas(ctx, idUsuario)
}

func (uc *amistadUseCase) GetSolicitudesEnviadas(ctx context.Context, idUsuario string) ([]entity.Amistad, error) {
	return uc.repo.GetSolicitudesEnviadas(ctx, idUsuario)
}

func (uc *amistadUseCase) GetAmigos(ctx context.Context, idUsuario string) ([]entity.Amistad, error) {
	return uc.repo.GetAmigos(ctx, idUsuario)
}

func (uc *amistadUseCase) GetEstadoConUsuario(ctx context.Context, idUsuarioA, idUsuarioB string) (*entity.Amistad, error) {
	a, err := uc.repo.GetEntreDosUsuarios(ctx, idUsuarioA, idUsuarioB)
	if err != nil {
		return nil, nil
	}
	return a, nil
}
