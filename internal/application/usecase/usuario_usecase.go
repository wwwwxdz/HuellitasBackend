package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
	"golang.org/x/crypto/bcrypt"
)

type UsuarioUseCase interface {
	Register(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error)
	GetStats(ctx context.Context) (repository.UsuarioStats, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
	UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error
	Delete(ctx context.Context, id string) error
}



type usuarioUseCase struct {
	repo repository.UsuarioRepository
}

func NewUsuarioUseCase(repo repository.UsuarioRepository) UsuarioUseCase {
	return &usuarioUseCase{repo}
}

func (uc *usuarioUseCase) Register(ctx context.Context, usuario *entity.Usuario) error {
	// Generar NanoID de 10 caracteres
	id, err := gonanoid.New(10)
	if err != nil {
		return err
	}
	usuario.IDUsuario = id

	// Setear valores por defecto si no vienen especificados
	if usuario.Rol == "" {
		usuario.Rol = "user"
	}
	// Activo por defecto es true en la entidad GORM, pero aquí aseguramos si es necesario.
	// Si queremos que sea true por defecto solo si no se especificó, podemos chequear
	// pero como Activo es bool, false es el valor cero.
	// En este caso, el Handler ya se encarga de pasar el valor del DTO.
	// Solo seteamos CreadoEn y ActualizadoEn que son responsabilidad del sistema.
	usuario.CreadoEn = time.Now()
	usuario.ActualizadoEn = time.Now()

	// Hashear contraseña
	hashed, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}
	usuario.Password = string(hashed)

	return uc.repo.Create(ctx, usuario)
}

func (uc *usuarioUseCase) GetByID(ctx context.Context, id string) (*entity.Usuario, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *usuarioUseCase) GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error) {
	return uc.repo.GetAll(ctx, limit, offset, filters)
}

func (uc *usuarioUseCase) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	return uc.repo.GetStats(ctx)
}


func (uc *usuarioUseCase) Update(ctx context.Context, usuario *entity.Usuario) error {
	usuario.ActualizadoEn = time.Now()

	// Solo hashear si viene una nueva contraseña
	if usuario.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("error procesando contraseña")
		}
		usuario.Password = string(hashed)
	}

	return uc.repo.Update(ctx, usuario)
}

func (uc *usuarioUseCase) UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error {
	return uc.repo.UpdatePermisos(ctx, id, permisos)
}


func (uc *usuarioUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
