package handlers

import (
	"fmt"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)
type LikeHandler struct {
	useCase usecase.LikeUseCase
	repo    repository.LikeRepository // Mantenemos repo solo para lectura directa si es necesario
}

func NewLikeHandler(uc usecase.LikeUseCase, repo repository.LikeRepository) *LikeHandler {
	return &LikeHandler{useCase: uc, repo: repo}
}

// Toggle godoc
// @Summary      Dar/quitar like
// @Description  Alterna el like de un usuario en un reporte
// @Tags         likes
// @Produce      json
// @Param        id         path   string  true  "ID del reporte"
// @Param        id_usuario query  string  true  "ID del usuario"
// @Success      200        {object}  map[string]interface{}
// @Router       /api/v1/reportes/{id}/likes [post]
func (h *LikeHandler) Toggle(c *gin.Context) {
	idReporte := c.Param("id")

	// Tomar el id del usuario autenticado desde el JWT
	idUsuarioRaw, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idUsuario := idUsuarioRaw.(string)

	fmt.Printf("[DEBUG LIKE] idUsuario: %q, idReporte: %q\n", idUsuario, idReporte)

	liked, total, err := h.useCase.Toggle(c.Request.Context(), idUsuario, idReporte)
	if err != nil {
		fmt.Printf("[DEBUG LIKE ERROR] %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("[DEBUG LIKE RESULT] liked: %t, total: %d\n", liked, total)

	c.JSON(http.StatusOK, gin.H{
		"liked":             liked,
		"total":             total,
		"liked_por_usuario": liked,
		"total_likes":       total,
	})
}

// GetLikes godoc
// @Summary      Obtener likes de un reporte
// @Description  Devuelve el total de likes y si el usuario actual dio like
// @Tags         likes
// @Produce      json
// @Param        id         path   string  true   "ID del reporte"
// @Param        id_usuario query  string  false  "ID del usuario (para saber si dio like)"
// @Success      200        {object}  map[string]interface{}
// @Router       /api/v1/reportes/{id}/likes [get]
func (h *LikeHandler) GetLikes(c *gin.Context) {
	idReporte := c.Param("id")

	total, err := h.repo.Count(c.Request.Context(), idReporte)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	liked := false
	idUsuario := c.Query("id_usuario")
	if idUsuario == "" {
		if val, exists := c.Get("id_usuario"); exists {
			idUsuario = val.(string)
		}
	}
	if idUsuario != "" {
		liked, _ = h.repo.UsuarioDioLike(c.Request.Context(), idUsuario, idReporte)
	}

	c.JSON(http.StatusOK, gin.H{
		"total":             total,
		"liked":             liked,
		"total_likes":       total,
		"liked_por_usuario": liked,
	})
}

// LikesPorUsuario godoc
// @Summary      Historial de likes del usuario
// @Description  Lista todos los reportes a los que un usuario dio like
// @Tags         likes
// @Produce      json
// @Param        id  path  string  true  "ID del usuario"
// @Success      200 {array} entity.LikeReporte
// @Router       /api/v1/usuarios/{id}/likes [get]
func (h *LikeHandler) LikesPorUsuario(c *gin.Context) {
	idUsuario := c.Param("id")

	likes, err := h.repo.LikesPorUsuario(c.Request.Context(), idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, likes)
}
