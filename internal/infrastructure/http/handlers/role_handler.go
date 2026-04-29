package handlers

import (
	"log"
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	useCase usecase.RoleUseCase
}

func NewRoleHandler(uc usecase.RoleUseCase) *RoleHandler {
	return &RoleHandler{uc}
}

// Create godoc
// @Summary      Crear rol
// @Description  Crea un nuevo rol con permisos personalizados
// @Tags         roles
// @Accept       json
// @Produce      json
// @Param        rol   body      dto.CreateRoleRequest  true  "Datos del rol"
// @Success      201   {object}  dto.RoleDTO
// @Router       /api/v1/roles [post]
func (h *RoleHandler) Create(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rol := entity.Role{
		Nombre:      req.Nombre,
		Slug:        req.Slug,
		Color:       req.Color,
		Descripcion: req.Descripcion,
		Permisos:    req.Permisos,
	}

	if err := h.useCase.Create(c.Request.Context(), &rol); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dto.ToRoleDTO(rol))
}

// GetAll godoc
// @Summary      Listar roles
// @Description  Obtiene todos los roles configurados
// @Tags         roles
// @Produce      json
// @Success      200   {array}   dto.RoleDTO
// @Router       /api/v1/roles [get]
func (h *RoleHandler) GetAll(c *gin.Context) {
	roles, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto.ToRoleDTOList(roles))
}

// Update godoc
// @Summary      Actualizar rol
// @Description  Actualiza nombre, slug o permisos de un rol
// @Tags         roles
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "ID del rol"
// @Param        rol   body      dto.UpdateRoleRequest  true  "Datos actualizados"
// @Success      200   {object}  dto.RoleDTO
// @Router       /api/v1/roles/{id} [put]
func (h *RoleHandler) Update(c *gin.Context) {
	id := c.Param("id")
	log.Printf("[RoleHandler] Intentando actualizar rol con ID: %s", id)

	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[RoleHandler] Error al bindear JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rol, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		log.Printf("[RoleHandler] Rol no encontrado con ID %s: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": "rol no encontrado"})
		return
	}

	if req.Nombre != nil { rol.Nombre = *req.Nombre }
	if req.Slug != nil { rol.Slug = *req.Slug }
	if req.Color != nil { rol.Color = *req.Color }
	if req.Descripcion != nil { rol.Descripcion = *req.Descripcion }
	if req.Permisos != nil { rol.Permisos = *req.Permisos }

	if err := h.useCase.Update(c.Request.Context(), rol); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToRoleDTO(*rol))
}

// Delete godoc
// @Summary      Eliminar rol
// @Description  Elimina un rol por su ID
// @Tags         roles
// @Produce      json
// @Param        id    path      string  true  "ID del rol"
// @Success      200   {object}  map[string]string
// @Router       /api/v1/roles/{id} [delete]
func (h *RoleHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.useCase.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mensaje": "rol eliminado"})
}
