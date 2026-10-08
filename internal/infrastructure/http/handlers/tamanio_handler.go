package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TamanioHandler struct {
	useCase usecase.TamanioUseCase
}

func NewTamanioHandler(uc usecase.TamanioUseCase) *TamanioHandler {
	return &TamanioHandler{useCase: uc}
}

func (h *TamanioHandler) GetAll(c *gin.Context) {
	tamanios, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tamanios)
}

func (h *TamanioHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	tamanio, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tamaño no encontrado"})
		return
	}
	c.JSON(http.StatusOK, tamanio)
}

func (h *TamanioHandler) Create(c *gin.Context) {
	var tamanio entity.Tamanio
	if err := c.ShouldBindJSON(&tamanio); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Create(c.Request.Context(), &tamanio); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, tamanio)
}

func (h *TamanioHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var tamanio entity.Tamanio
	if err := c.ShouldBindJSON(&tamanio); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tamanio.IDTamanio = id
	if err := h.useCase.Update(c.Request.Context(), &tamanio); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tamanio)
}

func (h *TamanioHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Tamaño eliminado correctamente"})
}
