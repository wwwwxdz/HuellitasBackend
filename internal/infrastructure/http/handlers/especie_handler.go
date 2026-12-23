package handlers

import (
	"mascotas/internal/application/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EspecieHandler struct {
	useCase usecase.EspecieUseCase
}

func NewEspecieHandler(uc usecase.EspecieUseCase) *EspecieHandler {
	return &EspecieHandler{uc}
}

// Create godoc
// @Summary      Crear especie
// @Description  Crea una nueva especie (Perro, Gato, etc.)
// @Tags         maestros
// @Accept       json
// @Produce      json
// @Param        req   body      map[string]string  true  "Nombre e icono_url opcional de la especie"
// @Success      201   {object}  entity.Especie
// @Router       /api/v1/especies [post]
func (h *EspecieHandler) Create(c *gin.Context) {
	var req struct {
		Nombre   string `json:"nombre" binding:"required"`
		IconoURL string `json:"icono_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	especie, err := h.useCase.Create(c.Request.Context(), req.Nombre, req.IconoURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, especie)
}

// GetAll godoc
// @Summary      Listar especies
// @Description  Obtiene todas las especies registradas
// @Tags         maestros
// @Produce      json
// @Success      200   {array}   entity.Especie
// @Router       /api/v1/especies [get]
func (h *EspecieHandler) GetAll(c *gin.Context) {
	especies, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, especies)
}

// Update godoc
// @Summary      Actualizar especie
// @Description  Actualiza el nombre de una especie existente
// @Tags         maestros
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "ID de la especie"
// @Param        req   body      map[string]string  true  "Nuevo nombre e icono_url opcional"
// @Success      200   {object}  entity.Especie
// @Router       /api/v1/especies/{id} [put]
func (h *EspecieHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Nombre   string  `json:"nombre" binding:"required"`
		IconoURL *string `json:"icono_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	especie, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "especie no encontrada"})
		return
	}

	especie.Nombre = req.Nombre
	if req.IconoURL != nil {
		especie.IconoURL = *req.IconoURL
	}
	if err := h.useCase.Update(c.Request.Context(), especie); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, especie)
}

// Delete godoc
// @Summary      Eliminar especie
// @Description  Elimina una especie por su ID
// @Tags         maestros
// @Param        id   path      string  true  "ID de la especie"
// @Success      200   {object}  map[string]string
// @Router       /api/v1/especies/{id} [delete]
func (h *EspecieHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "especie eliminada"})
}
