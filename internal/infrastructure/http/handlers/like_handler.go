package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LikeHandler struct {
	useCase usecase.LikeUseCase
}

func NewLikeHandler(uc usecase.LikeUseCase) *LikeHandler {
	return &LikeHandler{useCase: uc}
}

// Toggle godoc
// @Summary      Dar/quitar like
// @Description  Alterna el like del usuario autenticado (JWT) en un reporte
// @Tags         likes
// @Produce      json
// @Param        id   path      string  true  "ID del reporte (UUID)"
// @Success      200  {object}  dto.LikeEstadoDTO
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      429  {object}  map[string]interface{}  "Advertencia o bloqueo temporal por spam"
// @Router       /api/v1/reportes/{id}/likes [post]
func (h *LikeHandler) Toggle(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
		return
	}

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

	liked, total, err := h.useCase.Toggle(c.Request.Context(), idUsuario, idReporte)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo procesar el like"})
		return
	}

	c.JSON(http.StatusOK, dto.NewLikeEstadoDTO(liked, total))
}

// GetLikes godoc
// @Summary      Obtener likes de un reporte
// @Description  Devuelve el total de likes y si el usuario actual dio like
// @Tags         likes
// @Produce      json
// @Param        id          path   string  true   "ID del reporte (UUID)"
// @Param        id_usuario  query  string  false  "ID del usuario (opcional si no hay JWT)"
// @Success      200         {object}  dto.LikeEstadoDTO
// @Failure      400         {object}  map[string]string
// @Router       /api/v1/reportes/{id}/likes [get]
func (h *LikeHandler) GetLikes(c *gin.Context) {
	idReporte := c.Param("id")
	if _, err := uuid.Parse(idReporte); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de reporte inválido"})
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

	total, liked, err := h.useCase.GetLikes(c.Request.Context(), idReporte, idUsuario)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo obtener el estado de likes"})
		return
	}

	c.JSON(http.StatusOK, dto.NewLikeEstadoDTO(liked, total))
}

// LikesPorUsuario godoc
// @Summary      Historial de likes del usuario
// @Description  Lista de forma paginada los reportes a los que un usuario dio like
// @Tags         likes
// @Produce      json
// @Param        id     path   string  true   "ID del usuario (UUID)"
// @Param        page   query  int     false  "Número de página (default 1)"
// @Param        limit  query  int     false  "Elementos por página (default 20, max 100)"
// @Param        view   query  string  false  "Formato de respuesta: omitir para simplificado o 'feed' (LikeReporteFeedItemDTO)"
// @Success      200    {array}  dto.LikeReporteItemDTO
// @Failure      400    {object} map[string]string
// @Router       /api/v1/usuarios/{id}/likes [get]
func (h *LikeHandler) LikesPorUsuario(c *gin.Context) {
	idUsuario := c.Param("id")
	if _, err := uuid.Parse(idUsuario); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id de usuario inválido"})
		return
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

	likes, total, err := h.useCase.LikesPorUsuario(c.Request.Context(), idUsuario, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo obtener el historial de likes"})
		return
	}

	c.Header("X-Total-Count", strconv.FormatInt(total, 10))
	c.Header("X-Page", strconv.Itoa(page))
	c.Header("X-Limit", strconv.Itoa(limit))
	if c.Query("view") == "feed" {
		c.JSON(http.StatusOK, dto.ToLikeReporteFeedItemDTOList(likes))
		return
	}
	c.JSON(http.StatusOK, dto.ToLikeReporteItemDTOList(likes))
}
