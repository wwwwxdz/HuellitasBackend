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

	"github.com/google/uuid"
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
	UpdateFCMToken(ctx context.Context, id string, token string) error
	RequestRecoveryCode(ctx context.Context, identifier string) error
	RequestRegistrationCode(ctx context.Context, email string) error
	ResetPasswordWithCode(ctx context.Context, identifier, code, newPass string) error
	RegisterWithCode(ctx context.Context, email, code, nombre, password string) (*entity.Usuario, error)
	SearchMentions(ctx context.Context, query string) ([]entity.Usuario, error)
	GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error)
	Delete(ctx context.Context, id string) error
}

type usuarioUseCase struct {
	repo         repository.UsuarioRepository
	roleRepo     repository.RoleRepository
	emailService service.EmailService
}

func NewUsuarioUseCase(repo repository.UsuarioRepository, roleRepo repository.RoleRepository, emailService service.EmailService) UsuarioUseCase {
	return &usuarioUseCase{repo, roleRepo, emailService}
}

func (uc *usuarioUseCase) Register(ctx context.Context, usuario *entity.Usuario) error {
	// Generar UUID
	usuario.IDUsuario = uuid.New().String()

	// Setear valores por defecto si no vienen especificados
	if usuario.IDRol == "" {
		role, err := uc.roleRepo.GetBySlug(ctx, "user")
		if err == nil {
			usuario.IDRol = role.IDRole
		} else {
			// Fallback si no existe el seed (aunque debería existir)
			usuario.IDRol = "00000000-0000-0000-0000-000000000003"
		}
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

func (uc *usuarioUseCase) UpdateFCMToken(ctx context.Context, id string, token string) error {
	return uc.repo.UpdateFCMToken(ctx, id, token)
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
	_, _ = rand.Read(b)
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

func (uc *usuarioUseCase) RequestRegistrationCode(ctx context.Context, email string) error {
	// 1. Verificar si ya existe un usuario REAL (con password)
	user, err := uc.repo.GetByEmail(ctx, email)
	if err == nil && user.Password != "" {
		return errors.New("este correo ya está registrado")
	}

	// 2. Generar código de 6 dígitos
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	code := fmt.Sprintf("%06d", (uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2]))%1000000)

	expires := time.Now().Add(10 * time.Minute)

	if err != nil {
		// Crear usuario "fantasma"
		user = &entity.Usuario{
			IDUsuario:       uuid.New().String(),
			Email:           email,
			Nombre:          "Pendiente de Registro",
			Telefono:        "",
			Ciudad:          "",
			Departamento:    "",
			Provincia:       "",
			Distrito:        "",
			Password:        "", // Sin password no pueden loguear
			RecoveryCode:    code,
			RecoveryExpires: &expires,
			IDRol:           "00000000-0000-0000-0000-000000000003",
			CreadoEn:        time.Now(),
			ActualizadoEn:   time.Now(),
		}
		if err := uc.repo.Create(ctx, user); err != nil {
			return err
		}
	} else {
		// Actualizar código en usuario existente (si era un registro previo incompleto)
		user.RecoveryCode = code
		user.RecoveryExpires = &expires
		if err := uc.repo.Update(ctx, user); err != nil {
			return err
		}
	}

	return uc.emailService.SendRegistrationCode(email, code)
}

func (uc *usuarioUseCase) RegisterWithCode(ctx context.Context, email, code, nombre, password string) (*entity.Usuario, error) {
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("correo no encontrado")
	}

	if user.RecoveryCode == "" || user.RecoveryCode != code {
		return nil, errors.New("código de verificación inválido")
	}

	if user.RecoveryExpires == nil || time.Now().After(*user.RecoveryExpires) {
		return nil, errors.New("el código ha expirado")
	}

	// Hashear nueva contraseña
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("error procesando contraseña")
	}

	// Limpiar código y completar datos
	user.RecoveryCode = ""
	user.RecoveryExpires = nil
	user.Nombre = nombre
	user.Password = string(hashed)
	user.ActualizadoEn = time.Now()

	if err := uc.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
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


func (uc *usuarioUseCase) SearchMentions(ctx context.Context, query string) ([]entity.Usuario, error) {
	return uc.repo.SearchMentions(ctx, query, 10)
}

func (uc *usuarioUseCase) GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error) {
	return uc.repo.GetByNames(ctx, names)
}

func (uc *usuarioUseCase) Delete(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
