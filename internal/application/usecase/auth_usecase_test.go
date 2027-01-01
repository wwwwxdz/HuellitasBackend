package usecase

import (
	"context"
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"os"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type mockAuthUserRepo struct {
	repository.UsuarioRepository
	byEmail map[string]*entity.Usuario
	byID    map[string]*entity.Usuario
}

func (m *mockAuthUserRepo) GetByEmail(_ context.Context, email string) (*entity.Usuario, error) {
	if u, ok := m.byEmail[email]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (m *mockAuthUserRepo) GetByID(_ context.Context, id string) (*entity.Usuario, error) {
	if u, ok := m.byID[id]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (m *mockAuthUserRepo) GetForAuth(ctx context.Context, id string) (*entity.Usuario, error) {
	return m.GetByID(ctx, id)
}

func (m *mockAuthUserRepo) UpdateUltimoPing(_ context.Context, _ string) error { return nil }
func (m *mockAuthUserRepo) ClearUltimoPing(_ context.Context, _ string) error  { return nil }

type mockRefreshTokenRepo struct {
	tokens map[string]*entity.RefreshToken
}

func newMockRefreshTokenRepo() *mockRefreshTokenRepo {
	return &mockRefreshTokenRepo{tokens: make(map[string]*entity.RefreshToken)}
}

func (m *mockRefreshTokenRepo) Create(_ context.Context, token *entity.RefreshToken) error {
	cp := *token
	m.tokens[token.TokenHash] = &cp
	return nil
}

func (m *mockRefreshTokenRepo) FindActiveByHash(_ context.Context, tokenHash string) (*entity.RefreshToken, error) {
	rt, ok := m.tokens[tokenHash]
	if !ok || rt.Revocado || time.Now().After(rt.ExpiraEn) {
		return nil, errors.New("not found")
	}
	cp := *rt
	return &cp, nil
}

func (m *mockRefreshTokenRepo) RevokeByHash(_ context.Context, tokenHash string) error {
	if rt, ok := m.tokens[tokenHash]; ok {
		rt.Revocado = true
	}
	return nil
}

func (m *mockRefreshTokenRepo) RevokeAllByUsuario(_ context.Context, idUsuario string) error {
	for _, rt := range m.tokens {
		if rt.IDUsuario == idUsuario {
			rt.Revocado = true
		}
	}
	return nil
}

func TestAuth_LoginYRefreshToken_Rotacion(t *testing.T) {
	_ = os.Setenv("JWT_SECRET", "test-secret-huellitas")
	hashed, _ := bcrypt.GenerateFromPassword([]byte("clave123"), bcrypt.MinCost)
	u := &entity.Usuario{
		IDUsuario: "user-1",
		Nombre:    "Camila",
		Email:     "camila@huellitas.com",
		Password:  string(hashed),
		Role:      &entity.Role{Slug: "user"},
	}

	userRepo := &mockAuthUserRepo{
		byEmail: map[string]*entity.Usuario{u.Email: u},
		byID:    map[string]*entity.Usuario{u.IDUsuario: u},
	}
	refreshRepo := newMockRefreshTokenRepo()
	uc := NewAuthUseCase(userRepo, refreshRepo)

	loginResp, err := uc.Login(context.Background(), dto.LoginRequest{
		Email:    u.Email,
		Password: "clave123",
	})
	if err != nil {
		t.Fatalf("login falló: %v", err)
	}
	if loginResp.Token == "" || loginResp.RefreshToken == "" {
		t.Fatalf("esperaba token y refresh_token, got %+v", loginResp)
	}

	// Rotación del refresh token
	refreshed, err := uc.RefreshSession(context.Background(), loginResp.RefreshToken)
	if err != nil {
		t.Fatalf("refresh falló: %v", err)
	}
	if refreshed.Token == "" || refreshed.RefreshToken == "" || refreshed.RefreshToken == loginResp.RefreshToken {
		t.Fatalf("esperaba nuevo refresh_token rotado")
	}

	// Reusar el refresh token viejo debe fallar
	if _, err := uc.RefreshSession(context.Background(), loginResp.RefreshToken); !errors.Is(err, ErrRefreshTokenInvalido) {
		t.Fatalf("esperaba ErrRefreshTokenInvalido al reusar token rotado, got %v", err)
	}

	// Logout revoca el token vigente
	if err := uc.Logout(context.Background(), u.IDUsuario, refreshed.RefreshToken); err != nil {
		t.Fatalf("logout falló: %v", err)
	}
	if _, err := uc.RefreshSession(context.Background(), refreshed.RefreshToken); !errors.Is(err, ErrRefreshTokenInvalido) {
		t.Fatalf("esperaba ErrRefreshTokenInvalido tras logout, got %v", err)
	}
}

func TestAuth_RefreshSession_RechazaUsuarioBaneado(t *testing.T) {
	_ = os.Setenv("JWT_SECRET", "test-secret-huellitas")
	u := &entity.Usuario{
		IDUsuario:   "user-ban",
		Email:       "ban@huellitas.com",
		EstaBaneado: true,
	}
	userRepo := &mockAuthUserRepo{byID: map[string]*entity.Usuario{u.IDUsuario: u}}
	refreshRepo := newMockRefreshTokenRepo()
	raw := "token-plano-de-prueba"
	_ = refreshRepo.Create(context.Background(), &entity.RefreshToken{
		IDRefreshToken: "rt-1",
		IDUsuario:      u.IDUsuario,
		TokenHash:      hashRefreshToken(raw),
		ExpiraEn:       time.Now().Add(time.Hour),
	})

	uc := NewAuthUseCase(userRepo, refreshRepo)
	_, err := uc.RefreshSession(context.Background(), raw)
	if !errors.Is(err, ErrUsuarioBaneado) {
		t.Fatalf("esperaba ErrUsuarioBaneado, got %v", err)
	}
}
