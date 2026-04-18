package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ComentarioHandler struct {
	useCase usecase.ComentarioUseCase
}

func NewComentarioHandler(uc usecase.ComentarioUseCase) *ComentarioHandler {
	return &ComentarioHandler{useCase: uc}
}

// Comentar godoc
// @Summary      Comentar reporte
// @Description  Agrega un comentario a un reporte de mascota
// @Tags         comentarios
// @Accept       json
// @Produce      json
// @Param        id   path      string                    true  "ID del reporte"
// @Param        body body      dto.CreateComentarioRequest true "Contenido"
// @Success      201  {object}  dto.ComentarioDTO
// @Router       /api/v1/reportes/{id}/comentarios [post]
func (h *ComentarioHandler) Comentar(c *gin.Context) {
	idReporte := c.Param("id")

	var req dto.CreateComentarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idUsuario := c.Query("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_usuario requerido"})
		return
	}

	comentario, err := h.useCase.Comentar(c.Request.Context(), idReporte, idUsuario, req.Contenido)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToComentarioDTO(*comentario))
}

// Responder godoc
// @Summary      Responder comentario
// @Description  Responde a un comentario existente
// @Tags         comentarios
// @Accept       json
// @Produce      json
// @Param        id          path  string                    true  "ID del reporte"
// @Param        comentario_id path string                   true  "ID del comentario padre"
// @Param        body        body  dto.CreateComentarioRequest true "Contenido"
// @Success      201  {object}  dto.ComentarioDTO
// @Router       /api/v1/reportes/{id}/comentarios/{comentario_id}/responder [post]
func (h *ComentarioHandler) Responder(c *gin.Context) {
	idReporte := c.Param("id")
	idComentarioPadre := c.Param("comentario_id")

	var req dto.CreateComentarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idUsuario := c.Query("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_usuario requerido"})
		return
	}

	comentario, err := h.useCase.Responder(c.Request.Context(), idComentarioPadre, idReporte, idUsuario, req.Contenido)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToComentarioDTO(*comentario))
}

// Listar godoc
// @Summary      Listar comentarios
// @Description  Lista los comentarios de un reporte con sus respuestas
// @Tags         comentarios
// @Produce      json
// @Param        id  path  string  true  "ID del reporte"
// @Success      200 {array} dto.ComentarioDTO
// @Router       /api/v1/reportes/{id}/comentarios [get]
func (h *ComentarioHandler) Listar(c *gin.Context) {
	idReporte := c.Param("id")

	comentarios, err := h.useCase.ListarPorReporte(c.Request.Context(), idReporte)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToComentarioDTOList(comentarios))
}

// Eliminar godoc
// @Summary      Eliminar comentario
// @Description  Elimina lógicamente un comentario (solo el autor)
// @Tags         comentarios
// @Produce      json
// @Param        id            path  string  true  "ID del reporte"
// @Param        comentario_id path  string  true  "ID del comentario"
// @Success      200 {object} map[string]string
// @Router       /api/v1/reportes/{id}/comentarios/{comentario_id} [delete]
func (h *ComentarioHandler) Eliminar(c *gin.Context) {
	idComentario := c.Param("comentario_id")
	idUsuario := c.Query("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_usuario requerido"})
		return
	}

	if err := h.useCase.Eliminar(c.Request.Context(), idComentario, idUsuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comentario eliminado"})
}
