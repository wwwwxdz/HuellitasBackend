package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/infrastructure/persistence"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LikeComentarioHandler struct {
	useCase usecase.LikeComentarioUseCase
	repo    persistence.LikeComentarioRepository
}

func NewLikeComentarioHandler(uc usecase.LikeComentarioUseCase, repo persistence.LikeComentarioRepository) *LikeComentarioHandler {
	return &LikeComentarioHandler{useCase: uc, repo: repo}
}

// Toggle godoc
// @Summary      Dar/quitar like a comentario
// @Tags         comentarios
// @Param        comentario_id  path   string  true  "ID del comentario"
// @Param        id_usuario     query  string  true  "ID del usuario"
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/comentarios/{comentario_id}/likes [post]
func (h *LikeComentarioHandler) Toggle(c *gin.Context) {
	idComentario := c.Param("comentario_id")
	idUsuario := c.Query("id_usuario")
	if idUsuario == "" {
		if val, exists := c.Get("id_usuario"); exists {
			idUsuario = val.(string)
		}
	}
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "id_usuario requerido"})
		return
	}

	liked, total, err := h.useCase.Toggle(c.Request.Context(), idUsuario, idComentario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"liked": liked, "total": total})
}

// GetLikes godoc
// @Summary      Likes de un comentario
// @Tags         comentarios
// @Param        comentario_id  path   string  true   "ID del comentario"
// @Param        id_usuario     query  string  false  "ID del usuario"
// @Success      200  {object}  map[string]interface{}
// @Router       /api/v1/comentarios/{comentario_id}/likes [get]
func (h *LikeComentarioHandler) GetLikes(c *gin.Context) {
	idComentario := c.Param("comentario_id")

	total, err := h.repo.Count(c.Request.Context(), idComentario)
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
		liked, _ = h.repo.UsuarioDioLike(c.Request.Context(), idUsuario, idComentario)
	}

	c.JSON(http.StatusOK, gin.H{"total": total, "liked": liked})
}
