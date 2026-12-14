package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PelajeHandler struct {
	useCase usecase.PelajeUseCase
}

func NewPelajeHandler(uc usecase.PelajeUseCase) *PelajeHandler {
	return &PelajeHandler{useCase: uc}
}

func (h *PelajeHandler) GetAll(c *gin.Context) {
	pelajes, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pelajes)
}

func (h *PelajeHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	pelaje, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pelaje no encontrado"})
		return
	}
	c.JSON(http.StatusOK, pelaje)
}

func (h *PelajeHandler) Create(c *gin.Context) {
	var pelaje entity.Pelaje
	if err := c.ShouldBindJSON(&pelaje); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.useCase.Create(c.Request.Context(), &pelaje); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, pelaje)
}

func (h *PelajeHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var pelaje entity.Pelaje
	if err := c.ShouldBindJSON(&pelaje); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pelaje.IDPelaje = id
	if err := h.useCase.Update(c.Request.Context(), &pelaje); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pelaje)
}

func (h *PelajeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pelaje eliminado correctamente"})
}
