package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/service"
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
	UpdatePassword(ctx context.Context, id string, newPass string) error
	RequestRecoveryCode(ctx context.Context, identifier string) error
	ResetPasswordWithCode(ctx context.Context, identifier, code, newPass string) error
	Delete(ctx context.Context, id string) error
}

type usuarioUseCase struct {
	repo         repository.UsuarioRepository
	emailService service.EmailService
}

func NewUsuarioUseCase(repo repository.UsuarioRepository, emailService service.EmailService) UsuarioUseCase {
	return &usuarioUseCase{repo, emailService}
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

func (uc *usuarioUseCase) UpdatePassword(ctx context.Context, id string, newPass string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}
	return uc.repo.UpdatePassword(ctx, id, string(hashed))
}

func (uc *usuarioUseCase) RequestRecoveryCode(ctx context.Context, identifier string) error {
	// Buscar por email o teléfono
	user, err := uc.repo.GetByEmail(ctx, identifier)
	if err != nil {
		user, err = uc.repo.GetByTelefono(ctx, identifier)
		if err != nil {
			return errors.New("usuario no encontrado")
		}
	}

	// Generar código de 6 dígitos
	b := make([]byte, 3)
	rand.Read(b)
	code := fmt.Sprintf("%06d", (uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2]))%1000000)

	// Guardar en DB
	expires := time.Now().Add(10 * time.Minute)
	user.RecoveryCode = code
	user.RecoveryExpires = &expires

	if err := uc.repo.Update(ctx, user); err != nil {
		return err
	}

	// Enviar por email (si tiene) o loguear para el caso de teléfono
	return uc.emailService.SendRecoveryCode(user.Email, code)
}

func (uc *usuarioUseCase) ResetPasswordWithCode(ctx context.Context, identifier, code, newPass string) error {
	user, err := uc.repo.GetByEmail(ctx, identifier)
	if err != nil {
		user, err = uc.repo.GetByTelefono(ctx, identifier)
		if err != nil {
			return errors.New("usuario no encontrado")
		}
	}

	if user.RecoveryCode == "" || user.RecoveryCode != code {
		return errors.New("código de recuperación inválido")
	}

	if user.RecoveryExpires == nil || time.Now().After(*user.RecoveryExpires) {
		return errors.New("el código ha expirado")
	}

	// Hashear nueva contraseña
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}

	// Limpiar código y actualizar clave
	user.RecoveryCode = ""
	user.RecoveryExpires = nil
	user.Password = string(hashed)

	return uc.repo.Update(ctx, user)
}


func (uc *usuarioUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
