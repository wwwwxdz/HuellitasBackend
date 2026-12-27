package handlers

import (
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LikeComentarioHandler struct {
	useCase usecase.LikeComentarioUseCase
}

func NewLikeComentarioHandler(uc usecase.LikeComentarioUseCase) *LikeComentarioHandler {
	return &LikeComentarioHandler{useCase: uc}
}

// Toggle godoc
// @Summary      Dar/quitar like a comentario
// @Description  Alterna el like del usuario autenticado (JWT) en un comentario
// @Tags         comentarios
// @Produce      json
// @Param        comentario_id  path   string  true  "ID del comentario (UUID)"
// @Success      200  {object}  dto.LikeEstadoDTO
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      429  {object}  map[string]interface{}
// @Router       /api/v1/comentarios/{comentario_id}/likes [post]
func (h *LikeComentarioHandler) Toggle(c *gin.Context) {
	idComentario := c.Param("comentario_id")
	if _, err := uuid.Parse(idComentario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de comentario inválido"})
		return
	}

	// Tomar el id del usuario exclusivamente desde el JWT autenticado (previene suplantación/IDOR)
	idUsuarioRaw, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}
	idUsuario, ok := idUsuarioRaw.(string)
	if !ok || idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	liked, total, err := h.useCase.Toggle(c.Request.Context(), idUsuario, idComentario)
	if err != nil {
		if errors.Is(err, repository.ErrComentarioNoEncontrado) {
			c.JSON(http.StatusNotFound, gin.H{"error": "comentario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo procesar el like del comentario"})
		return
	}

	c.JSON(http.StatusOK, dto.NewLikeEstadoDTO(liked, total))
}

// GetLikes godoc
// @Summary      Likes de un comentario
// @Description  Devuelve el total de likes del comentario y si el usuario actual dio like
// @Tags         comentarios
// @Produce      json
// @Param        comentario_id  path   string  true   "ID del comentario (UUID)"
// @Param        id_usuario     query  string  false  "ID del usuario (opcional si no hay JWT)"
// @Success      200  {object}  dto.LikeEstadoDTO
// @Failure      400  {object}  map[string]string
// @Router       /api/v1/comentarios/{comentario_id}/likes [get]
func (h *LikeComentarioHandler) GetLikes(c *gin.Context) {
	idComentario := c.Param("comentario_id")
	if _, err := uuid.Parse(idComentario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de comentario inválido"})
		return
	}

	var idUsuario string
	if val, exists := c.Get("id_usuario"); exists {
		if str, ok := val.(string); ok {
			idUsuario = str
		}
	}
	if idUsuario == "" {
		if q := c.Query("id_usuario"); q != "" {
			if _, err := uuid.Parse(q); err == nil {
				idUsuario = q
			}
		}
	}

	total, liked, err := h.useCase.GetLikes(c.Request.Context(), idComentario, idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo obtener el estado de likes del comentario"})
		return
	}

	c.JSON(http.StatusOK, dto.NewLikeEstadoDTO(liked, total))
}
