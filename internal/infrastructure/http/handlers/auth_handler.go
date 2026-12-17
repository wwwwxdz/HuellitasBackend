package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"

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
// @Summary      Obtener perfil autenticado
// @Description  Devuelve los datos esenciales de sesión y permisos del usuario autenticado (ligero, sin conteos de perfil)
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.UsuarioSesionDTO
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
	idUsuario, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	if err := h.useCase.Logout(c.Request.Context(), idUsuario.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al cerrar sesión"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "sesión cerrada"})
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
