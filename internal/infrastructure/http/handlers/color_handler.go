package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ColorHandler struct {
	useCase usecase.ColorUseCase
}

func NewColorHandler(uc usecase.ColorUseCase) *ColorHandler {
	return &ColorHandler{useCase: uc}
}

func (h *ColorHandler) GetAll(c *gin.Context) {
	colores, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, colores)
}

func (h *ColorHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	color, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Color no encontrado"})
		return
	}
	c.JSON(http.StatusOK, color)
}

func (h *ColorHandler) Create(c *gin.Context) {
	var color entity.Color
	if err := c.ShouldBindJSON(&color); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Create(c.Request.Context(), &color); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, color)
}

func (h *ColorHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var color entity.Color
	if err := c.ShouldBindJSON(&color); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	color.IDColor = id
	if err := h.useCase.Update(c.Request.Context(), &color); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, color)
}

func (h *ColorHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Color eliminado correctamente"})
}
