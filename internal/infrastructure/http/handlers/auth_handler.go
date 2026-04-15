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

// Login godoc
// @Summary      Iniciar sesión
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
