package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	defaultUserRoleID    = "c0000000-0000-0000-0000-000000000002"
	refreshTokenDuration = 30 * 24 * time.Hour
)

var (
	ErrGoogleTokenInvalido   = errors.New("token de Google inválido o no verificado")
	ErrFacebookTokenInvalido = errors.New("token de Facebook inválido")
	ErrFacebookSinEmail      = errors.New("Tu cuenta de Facebook no tiene un correo electrónico asociado.")
	ErrUsuarioBaneado        = errors.New("usuario baneado")
	ErrRefreshTokenInvalido  = errors.New("refresh token inválido o expirado")
)

type AuthUseCase interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	LoginWithGoogle(ctx context.Context, accessToken string) (*dto.LoginResponse, error)
	LoginWithFacebook(ctx context.Context, accessToken string) (*dto.LoginResponse, error)
	RefreshSession(ctx context.Context, rawRefreshToken string) (*dto.LoginResponse, error)
	Logout(ctx context.Context, idUsuario, rawRefreshToken string) error
	Heartbeat(ctx context.Context, idUsuario string) error
	Me(ctx context.Context, idUsuario string) (*dto.UsuarioPublicoDTO, error)
}

type authUseCase struct {
	repo        repository.UsuarioRepository
	refreshRepo repository.RefreshTokenRepository
}

func NewAuthUseCase(repo repository.UsuarioRepository, refreshRepo repository.RefreshTokenRepository) AuthUseCase {
	return &authUseCase{
		repo:        repo,
		refreshRepo: refreshRepo,
	}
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

	return uc.generarSesionLogin(ctx, usuario)
}

type googleUserInfo struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type googleTokenInfo struct {
	Aud string `json:"aud"`
}

func (uc *authUseCase) LoginWithGoogle(ctx context.Context, accessToken string) (*dto.LoginResponse, error) {
	tokenClean := strings.TrimSpace(accessToken)
	if tokenClean == "" {
		return nil, ErrGoogleTokenInvalido
	}

	userInfo, err := uc.fetchGoogleUserInfo(ctx, tokenClean)
	if err != nil {
		return nil, err
	}

	if clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")); clientID != "" {
		if err := uc.verifyGoogleTokenAudience(ctx, tokenClean, clientID); err != nil {
			return nil, err
		}
	}

	email := strings.ToLower(strings.TrimSpace(userInfo.Email))
	return uc.loginOrRegisterOAuthUser(ctx, email, userInfo.Name, userInfo.Picture)
}

type facebookUserInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	} `json:"picture"`
}

func (uc *authUseCase) LoginWithFacebook(ctx context.Context, accessToken string) (*dto.LoginResponse, error) {
	tokenClean := strings.TrimSpace(accessToken)
	if tokenClean == "" {
		return nil, ErrFacebookTokenInvalido
	}

	userInfo, err := uc.fetchFacebookUserInfo(ctx, tokenClean)
	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(userInfo.Email))
	if email == "" {
		return nil, ErrFacebookSinEmail
	}

	return uc.loginOrRegisterOAuthUser(ctx, email, userInfo.Name, userInfo.Picture.Data.URL)
}

func (uc *authUseCase) fetchFacebookUserInfo(ctx context.Context, accessToken string) (*facebookUserInfo, error) {
	endpoint := "https://graph.facebook.com/v20.0/me?fields=id,name,email,picture.type(large)&access_token=" + url.QueryEscape(accessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, ErrFacebookTokenInvalido
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, ErrFacebookTokenInvalido
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrFacebookTokenInvalido
	}

	var info facebookUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, ErrFacebookTokenInvalido
	}

	if strings.TrimSpace(info.ID) == "" || strings.TrimSpace(info.Name) == "" {
		return nil, ErrFacebookTokenInvalido
	}

	return &info, nil
}

func (uc *authUseCase) loginOrRegisterOAuthUser(ctx context.Context, email, nombre, fotoPerfil string) (*dto.LoginResponse, error) {
	usuario, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}

		usuario, err = uc.createOAuthUser(ctx, email, nombre, fotoPerfil)
		if err != nil {
			return nil, err
		}
	} else {
		if usuario.EstaBaneado {
			return nil, ErrUsuarioBaneado
		}
		if strings.TrimSpace(usuario.FotoPerfil) == "" && strings.TrimSpace(fotoPerfil) != "" {
			usuario.FotoPerfil = strings.TrimSpace(fotoPerfil)
			usuario.ActualizadoEn = time.Now()
			_ = uc.repo.Update(ctx, usuario)
		}
	}

	return uc.generarSesionLogin(ctx, usuario)
}

func (uc *authUseCase) fetchGoogleUserInfo(ctx context.Context, accessToken string) (*googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v3/userinfo", nil)
	if err != nil {
		return nil, ErrGoogleTokenInvalido
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, ErrGoogleTokenInvalido
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrGoogleTokenInvalido
	}

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, ErrGoogleTokenInvalido
	}

	if strings.TrimSpace(info.Email) == "" || !info.EmailVerified {
		return nil, ErrGoogleTokenInvalido
	}

	return &info, nil
}

func (uc *authUseCase) verifyGoogleTokenAudience(ctx context.Context, accessToken, expectedClientID string) error {
	endpoint := "https://www.googleapis.com/oauth2/v3/tokeninfo?access_token=" + url.QueryEscape(accessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ErrGoogleTokenInvalido
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ErrGoogleTokenInvalido
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ErrGoogleTokenInvalido
	}

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return ErrGoogleTokenInvalido
	}

	if info.Aud != expectedClientID {
		return ErrGoogleTokenInvalido
	}

	return nil
}

func (uc *authUseCase) createOAuthUser(ctx context.Context, email, rawName, fotoPerfil string) (*entity.Usuario, error) {
	nombre := strings.TrimSpace(rawName)
	if nombre == "" {
		nombre = strings.Split(email, "@")[0]
	}

	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return nil, fmt.Errorf("error generando credenciales: %w", err)
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(randomBytes)), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("error procesando contraseña")
	}

	now := time.Now()
	nuevo := &entity.Usuario{
		IDUsuario:     uuid.New().String(),
		Nombre:        nombre,
		Email:         email,
		Telefono:      "",
		Password:      string(hashed),
		FotoPerfil:    strings.TrimSpace(fotoPerfil),
		IDRol:         defaultUserRoleID,
		IsVerificado:  true,
		CreadoEn:      now,
		ActualizadoEn: now,
	}

	if err := uc.repo.Create(ctx, nuevo); err != nil {
		return nil, err
	}

	// Recargar con Role pre-cargado para emitir el JWT y la respuesta completos
	return uc.repo.GetByEmail(ctx, email)
}

func (uc *authUseCase) generarSesionLogin(ctx context.Context, usuario *entity.Usuario) (*dto.LoginResponse, error) {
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
		"id_usuario":   usuario.IDUsuario,
		"email":        usuario.Email,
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

	var refreshToken string
	if uc.refreshRepo != nil && !usuario.EstaBaneado {
		if raw, hash, err := generarRefreshTokenSeguro(); err == nil {
			rt := &entity.RefreshToken{
				IDRefreshToken: uuid.New().String(),
				IDUsuario:      usuario.IDUsuario,
				TokenHash:      hash,
				ExpiraEn:       now.Add(refreshTokenDuration),
				Revocado:       false,
				CreadoEn:       now,
			}
			if err := uc.refreshRepo.Create(ctx, rt); err == nil {
				refreshToken = raw
			}
		}
	}

	return &dto.LoginResponse{
		Token:        tokenString,
		RefreshToken: refreshToken,
		Usuario:      dto.ToUsuarioPublicoDTO(*usuario),
	}, nil
}

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generarRefreshTokenSeguro() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	return raw, hashRefreshToken(raw), nil
}

func (uc *authUseCase) RefreshSession(ctx context.Context, rawRefreshToken string) (*dto.LoginResponse, error) {
	clean := strings.TrimSpace(rawRefreshToken)
	if clean == "" || uc.refreshRepo == nil {
		return nil, ErrRefreshTokenInvalido
	}

	hash := hashRefreshToken(clean)
	stored, err := uc.refreshRepo.FindActiveByHash(ctx, hash)
	if err != nil || stored == nil {
		return nil, ErrRefreshTokenInvalido
	}

	// Rotación: invalidar el refresh token usado (un solo uso)
	_ = uc.refreshRepo.RevokeByHash(ctx, hash)

	usuario, err := uc.repo.GetForAuth(ctx, stored.IDUsuario)
	if err != nil || usuario == nil {
		return nil, ErrRefreshTokenInvalido
	}

	if usuario.EstaBaneado {
		_ = uc.refreshRepo.RevokeAllByUsuario(ctx, usuario.IDUsuario)
		return nil, ErrUsuarioBaneado
	}

	return uc.generarSesionLogin(ctx, usuario)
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

func (uc *authUseCase) Logout(ctx context.Context, idUsuario, rawRefreshToken string) error {
	// Revocar refresh token específico o todas las sesiones persistentes del usuario
	if uc.refreshRepo != nil {
		if clean := strings.TrimSpace(rawRefreshToken); clean != "" {
			_ = uc.refreshRepo.RevokeByHash(ctx, hashRefreshToken(clean))
		} else {
			_ = uc.refreshRepo.RevokeAllByUsuario(ctx, idUsuario)
		}
	}
	// Cerrar WebSockets activos primero para evitar que un Pong posterior vuelva a marcar online
	ws.GetNotificationHub().DisconnectUser(idUsuario)
	ws.GetChatHub().DisconnectUser(idUsuario)
	return uc.repo.ClearUltimoPing(ctx, idUsuario)
}

func (uc *authUseCase) Heartbeat(ctx context.Context, idUsuario string) error {
	return uc.repo.UpdateUltimoPing(ctx, idUsuario)
}


