package handlers

import (
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RazaHandler struct {
	useCase usecase.RazaUseCase
}

func NewRazaHandler(uc usecase.RazaUseCase) *RazaHandler {
	return &RazaHandler{uc}
}

// Create godoc
// @Summary      Crear raza
// @Description  Crea una nueva raza asociada a una especie
// @Tags         maestros
// @Accept       json
// @Produce      json
// @Param        req   body      map[string]string  true  "Datos de la raza"
// @Success      201   {object}  entity.Raza
// @Router       /api/v1/razas [post]
func (h *RazaHandler) Create(c *gin.Context) {
	var req struct {
		IDEspecie string `json:"id_especie" binding:"required"`
		Nombre    string `json:"nombre" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	raza, err := h.useCase.Create(c.Request.Context(), req.IDEspecie, req.Nombre)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, raza)
}

// GetAll godoc
// @Summary      Listar razas
// @Description  Obtiene todas las razas registradas
// @Tags         maestros
// @Produce      json
// @Param        id_especie  query     string  false  "Filtrar por especie"
// @Success      200         {array}   entity.Raza
// @Router       /api/v1/razas [get]
func (h *RazaHandler) GetAll(c *gin.Context) {
	idEspecie := c.Query("id_especie")
	
	var razas []entity.Raza
	var err error

	if idEspecie != "" {
		razas, err = h.useCase.GetByEspecie(c.Request.Context(), idEspecie)
	} else {
		razas, err = h.useCase.GetAll(c.Request.Context())
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, razas)
}

// Update godoc
// @Summary      Actualizar raza
// @Description  Actualiza los datos de una raza existente
// @Tags         maestros
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "ID de la raza"
// @Param        req   body      map[string]string  true  "Nuevos datos"
// @Success      200   {object}  entity.Raza
// @Router       /api/v1/razas/{id} [put]
func (h *RazaHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		IDEspecie string `json:"id_especie" binding:"required"`
		Nombre    string `json:"nombre" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	raza, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "raza no encontrada"})
		return
	}

	raza.IDEspecie = req.IDEspecie
	raza.Nombre = req.Nombre
	if err := h.useCase.Update(c.Request.Context(), raza); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, raza)
}

// Delete godoc
// @Summary      Eliminar raza
// @Description  Elimina una raza por su ID
// @Tags         maestros
// @Param        id   path      string  true  "ID de la raza"
// @Success      200   {object}  map[string]string
// @Router       /api/v1/razas/{id} [delete]
func (h *RazaHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "raza eliminada"})
}
