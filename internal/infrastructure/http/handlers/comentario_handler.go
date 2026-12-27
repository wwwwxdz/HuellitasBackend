package handlers

import (
	"errors"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
// @Param        id   path      string                      true  "ID del reporte (UUID)"
// @Param        body body      dto.CreateComentarioRequest true  "Contenido"
// @Success      201  {object}  dto.ComentarioDTO
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/reportes/{id}/comentarios [post]
func (h *ComentarioHandler) Comentar(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateComentarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comentario, err := h.useCase.Comentar(c.Request.Context(), idReporte, idUsuario, req.Contenido)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrContenidoVacio):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrReporteNoEncontrado):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo crear el comentario"})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.ToComentarioDTO(*comentario))
}

// Responder godoc
// @Summary      Responder comentario
// @Description  Responde a un comentario existente dentro del mismo reporte
// @Tags         comentarios
// @Accept       json
// @Produce      json
// @Param        id             path  string                      true  "ID del reporte (UUID)"
// @Param        comentario_id  path  string                      true  "ID del comentario padre (UUID)"
// @Param        body           body  dto.CreateComentarioRequest true  "Contenido"
// @Success      201  {object}  dto.ComentarioDTO
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /api/v1/reportes/{id}/comentarios/{comentario_id}/responder [post]
func (h *ComentarioHandler) Responder(c *gin.Context) {
	idReporte := c.Param("id")
	idComentarioPadre := c.Param("comentario_id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}
	if _, err := uuid.Parse(idComentarioPadre); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de comentario padre inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var req dto.CreateComentarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comentario, err := h.useCase.Responder(c.Request.Context(), idComentarioPadre, idReporte, idUsuario, req.Contenido)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrContenidoVacio):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, usecase.ErrReporteNoEncontrado), errors.Is(err, usecase.ErrComentarioPadreInvalido):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo crear la respuesta"})
		}
		return
	}

	c.JSON(http.StatusCreated, dto.ToComentarioDTO(*comentario))
}

// Listar godoc
// @Summary      Listar comentarios
// @Description  Lista de forma paginada los comentarios raíz de un reporte con su árbol de respuestas
// @Tags         comentarios
// @Produce      json
// @Param        id     path   string  true   "ID del reporte (UUID)"
// @Param        page   query  int     false  "Número de página (default 1)"
// @Param        limit  query  int     false  "Comentarios raíz por página (default 20, max 100)"
// @Success      200 {array} dto.ComentarioDTO
// @Failure      400 {object} map[string]string
// @Router       /api/v1/reportes/{id}/comentarios [get]
func (h *ComentarioHandler) Listar(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	idUsuarioStr, _ := getAuthUserID(c)
	if idUsuarioStr == "" {
		if q := c.Query("id_usuario"); q != "" {
			if _, err := uuid.Parse(q); err == nil {
				idUsuarioStr = q
			}
		}
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	comentarios, total, err := h.useCase.ListarPorReporte(c.Request.Context(), idReporte, idUsuarioStr, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudieron obtener los comentarios"})
		return
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Page", strconv.Itoa(page))
	c.Header("X-Limit", strconv.Itoa(limit))
	c.JSON(http.StatusOK, dto.ToComentarioDTOList(comentarios))
}

// Eliminar godoc
// @Summary      Eliminar comentario
// @Description  Elimina lógicamente un comentario y sus respuestas (solo el autor o staff)
// @Tags         comentarios
// @Produce      json
// @Param        id             path  string  true  "ID del reporte (UUID)"
// @Param        comentario_id  path  string  true  "ID del comentario (UUID)"
// @Success      200 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      401 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Router       /api/v1/reportes/{id}/comentarios/{comentario_id} [delete]
func (h *ComentarioHandler) Eliminar(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

	idComentario := c.Param("comentario_id")
	if _, err := uuid.Parse(idComentario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de comentario inválido"})
		return
	}

	idUsuario, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	var rolStr string
	if rol, exists := c.Get("rol"); exists {
		if s, ok := rol.(string); ok {
			rolStr = s
		}
	}

	if err := h.useCase.Eliminar(c.Request.Context(), idReporte, idComentario, idUsuario, rolStr); err != nil {
		if errors.Is(err, repository.ErrComentarioNoEncontrado) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo eliminar el comentario"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comentario eliminado"})
}
