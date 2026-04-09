package usecase

import (
	"context"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type UsuarioUseCase interface {
	Register(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetAll(ctx context.Context) ([]entity.Usuario, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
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

	// Setear valores por defecto
	usuario.Rol = "user"
	usuario.Activo = true
	usuario.CreadoEn = time.Now()
	usuario.ActualizadoEn = time.Now()

	// NOTA: El hasheo de contraseña debería ir aquí antes de guardar
	// Por ahora lo guardamos directo para pruebas iniciales si así lo prefieres,
	// pero lo ideal es usar bcrypt.

	return uc.repo.Create(ctx, usuario)
}

func (uc *usuarioUseCase) GetByID(ctx context.Context, id string) (*entity.Usuario, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *usuarioUseCase) GetAll(ctx context.Context) ([]entity.Usuario, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *usuarioUseCase) Update(ctx context.Context, usuario *entity.Usuario) error {
	usuario.ActualizadoEn = time.Now()
	return uc.repo.Update(ctx, usuario)
}
