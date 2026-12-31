package handlers

import (
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/ws"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	useCase usecase.AuthUseCase
}

func NewAuthHandler(uc usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{useCase: uc}
}

// Me godoc
// @Summary      Obtener usuario autenticado
// @Description  Devuelve el perfil y permisos actuales del usuario autenticado
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.UsuarioPublicoDTO
// @Failure      401  {object}  map[string]string
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	idUsuario, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	resp, err := h.useCase.Me(c.Request.Context(), idUsuario.(string))
	if err != nil {
		if err.Error() == "usuario baneado" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":  "usuario baneado",
				"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
			})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Logout godoc
// @Summary      Cerrar sesión
// @Description  Marca al usuario como inactivo (offline)
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.LogoutRequest
	_ = c.ShouldBindJSON(&req) // Opcional: mantiene compatibilidad con clientes que no envían body

	if err := h.useCase.Logout(c.Request.Context(), idUsuario, req.RefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al cerrar sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "sesión cerrada"})
}

// Refresh godoc
// @Summary      Renovar sesión (Refresh Token)
// @Description  Valida y rota el refresh_token (30 días) emitiendo un nuevo par JWT + refresh_token sin pedir credenciales
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RefreshTokenRequest  true  "Refresh token vigente"
// @Success      200   {object}  dto.LoginResponse
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Router       /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token requerido"})
		return
	}

	resp, err := h.useCase.RefreshSession(c.Request.Context(), req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrUsuarioBaneado):
			c.JSON(http.StatusForbidden, gin.H{
				"error":  "usuario baneado",
				"reason": "Tu acceso está restringido. Solo puedes enviar una apelación.",
			})
		default:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "sesión expirada o refresh token inválido"})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}// @Summary      Iniciar sesión
// @Description  Autentica a un moderador o admin y devuelve un token JWT
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credenciales  body      dto.LoginRequest   true  "Credenciales"
// @Success      200           {object}  dto.LoginResponse
// @Failure      401           {object}  map[string]string
// @Failure      403           {object}  map[string]string
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	resp, err := h.useCase.Login(c.Request.Context(), req)
	if err != nil {
		switch err.Error() {
		case "acceso denegado":
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		case "usuario baneado":
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GoogleLogin godoc
// @Summary      Iniciar sesión o registrarse con Google
// @Description  Verifica el access_token de Google OAuth 2.0, crea el usuario si no existe y devuelve un token JWT de sesión
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.GoogleLoginRequest  true  "Access token de Google"
// @Success      200   {object}  dto.LoginResponse
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Router       /auth/google [post]
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req dto.GoogleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.AccessToken) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "access_token es requerido"})
		return
	}

	resp, err := h.useCase.LoginWithGoogle(c.Request.Context(), req.AccessToken)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrUsuarioBaneado):
			c.JSON(http.StatusForbidden, gin.H{"error": "usuario baneado"})
		case errors.Is(err, usecase.ErrGoogleTokenInvalido):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error autenticando con Google"})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// FacebookLogin godoc
// @Summary      Iniciar sesión o registrarse con Facebook
// @Description  Verifica el access_token de Facebook Graph API, crea el usuario si no existe y devuelve un token JWT de sesión
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.FacebookLoginRequest  true  "Access token de Facebook"
// @Success      200   {object}  dto.LoginResponse
// @Failure      400   {object}  map[string]string
// @Failure      401   {object}  map[string]string
// @Failure      403   {object}  map[string]string
// @Router       /auth/facebook [post]
func (h *AuthHandler) FacebookLogin(c *gin.Context) {
	var req dto.FacebookLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.AccessToken) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "access_token es requerido"})
		return
	}

	resp, err := h.useCase.LoginWithFacebook(c.Request.Context(), req.AccessToken)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrUsuarioBaneado):
			c.JSON(http.StatusForbidden, gin.H{"error": "usuario baneado"})
		case errors.Is(err, usecase.ErrFacebookSinEmail):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrFacebookTokenInvalido):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error autenticando con Facebook"})
		}
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Heartbeat godoc
// @Summary      Heartbeat de sesión
// @Description  Mantiene al usuario marcado como activo (online). Llamar cada 30 segundos.
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /auth/heartbeat [post]
func (h *AuthHandler) Heartbeat(c *gin.Context) {
	idUsuario, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	if err := h.useCase.Heartbeat(c.Request.Context(), idUsuario.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error en heartbeat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// IssueWSTicket godoc
// @Summary      Emitir ticket temporal de WebSocket
// @Description  Emite un ticket aleatorio de un solo uso válido por 30 segundos para autenticar WebSockets sin exponer el JWT en la URL
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]string
// @Router       /auth/ws-ticket [post]
func (h *AuthHandler) IssueWSTicket(c *gin.Context) {
	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	email, _ := c.Get("email")
	rol, _ := c.Get("rol")
	permisos, _ := c.Get("permisos")
	estaBaneado, _ := c.Get("esta_baneado")
	bannedBool, _ := estaBaneado.(bool)

	ticket, expiresIn, err := ws.IssueTicket(ws.WSTicketClaims{
		IDUsuario:   idUsuario,
		Email:       email,
		Rol:         rol,
		Permisos:    permisos,
		EstaBaneado: bannedBool,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo generar el ticket de WebSocket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ticket":     ticket,
		"expires_in": expiresIn,
	})
}
