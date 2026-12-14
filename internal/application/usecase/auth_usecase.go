package usecase

import (
	"context"
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/repository"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)


type AuthUseCase interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	Logout(ctx context.Context, idUsuario string) error
	Heartbeat(ctx context.Context, idUsuario string) error
	Me(ctx context.Context, idUsuario string) (*dto.UsuarioPublicoDTO, error)
}

type authUseCase struct {
	repo repository.UsuarioRepository
}

func NewAuthUseCase(repo repository.UsuarioRepository) AuthUseCase {
	return &authUseCase{repo: repo}
}

func (uc *authUseCase) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	usuario, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("credenciales incorrectas")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("credenciales incorrectas")
	}

	// Nota: Permitimos el login para que el usuario pueda obtener un token y enviar su apelación.
	// El bloqueo real se hará en los middlewares de las rutas protegidas.
	if usuario.EstaBaneado {
		println("[AUTH] Login permitido para usuario baneado (solo para apelación): " + usuario.Email)
	}

	// Determinar rol y permisos finales
	rolSlug := "user"
	permisos := usuario.Permisos

	if usuario.Role != nil {
		rolSlug = usuario.Role.Slug
		if len(usuario.Role.Permisos) > 0 {
			permisos = usuario.Role.Permisos
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id_usuario": usuario.IDUsuario,
		"email":      usuario.Email,
		"rol":          rolSlug,
		"permisos":     permisos,
		"esta_baneado": usuario.EstaBaneado,
		"exp":          time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return nil, errors.New("error generando token")
	}

	// Marcar último login y poner online de inmediato
	now := time.Now()
	usuario.UltimoLogin = &now
	usuario.UltimoPing = &now
	_ = uc.repo.UpdateUltimoPing(ctx, usuario.IDUsuario)

	return &dto.LoginResponse{
		Token:   tokenString,
		Usuario: dto.ToUsuarioPublicoDTO(*usuario),
	}, nil
}

func (uc *authUseCase) Me(ctx context.Context, idUsuario string) (*dto.UsuarioPublicoDTO, error) {
	usuario, err := uc.repo.GetByID(ctx, idUsuario)
	if err != nil {
		return nil, errors.New("usuario no encontrado")
	}
	if usuario.EstaBaneado {
		println("[AUTH] Sesión bloqueada en /me: usuario baneado (ID: " + idUsuario + ")")
		return nil, errors.New("usuario baneado")
	}
	result := dto.ToUsuarioPublicoDTO(*usuario)
	return &result, nil
}

func (uc *authUseCase) Logout(ctx context.Context, idUsuario string) error {
	return uc.repo.ClearUltimoPing(ctx, idUsuario)
}

func (uc *authUseCase) Heartbeat(ctx context.Context, idUsuario string) error {
	return uc.repo.UpdateUltimoPing(ctx, idUsuario)
}


