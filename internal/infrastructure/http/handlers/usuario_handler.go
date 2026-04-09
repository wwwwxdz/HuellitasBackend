package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/application/usecase"
	"mascotas/internal/domain/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UsuarioHandler struct {
	useCase usecase.UsuarioUseCase
}

func NewUsuarioHandler(uc usecase.UsuarioUseCase) *UsuarioHandler {
	return &UsuarioHandler{uc}
}

// Register godoc
// @Summary      Registrar usuario
// @Description  Registra un nuevo usuario en la plataforma
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        usuario  body      dto.CreateUsuarioRequest  true  "Datos del registro"
// @Success      201      {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios [post]
func (h *UsuarioHandler) Register(c *gin.Context) {
	var req dto.CreateUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a Entidad
	usuario := entity.Usuario{
		Nombre:   req.Nombre,
		Email:    req.Email,
		Password: req.Password,
		Telefono: req.Telefono,
		Ciudad:   req.Ciudad,
		Distrito: req.Distrito,
	}

	if err := h.useCase.Register(c.Request.Context(), &usuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Devolver el perfil reducido
	c.JSON(http.StatusCreated, dto.ToUsuarioPublicoDTO(usuario))
}

// GetByID godoc
// @Summary      Obtener perfil
// @Description  Obtiene el perfil público de un usuario por su ID
// @Tags         usuarios
// @Produce      json
// @Param        id   path      string  true  "ID del usuario"
// @Success      200  {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios/{id} [get]
func (h *UsuarioHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	usuario, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTO(*usuario))
}

// GetAll godoc
// @Summary      Listar todos los usuarios
// @Description  Obtiene una lista de todos los usuarios registrados
// @Tags         usuarios
// @Produce      json
// @Success      200  {array}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios [get]
func (h *UsuarioHandler) GetAll(c *gin.Context) {
	usuarios, err := h.useCase.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTOList(usuarios))
}

// Update godoc
// @Summary      Actualizar perfil
// @Description  Actualiza los datos del perfil de un usuario
// @Tags         usuarios
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "ID del usuario"
// @Param        datos body      dto.UpdateUsuarioRequest  true  "Nuevos datos"
// @Success      200   {object}  dto.UsuarioPublicoDTO
// @Router       /api/v1/usuarios/{id} [put]
func (h *UsuarioHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a Entidad
	usuario := entity.Usuario{
		IDUsuario:  id,
		Nombre:     req.Nombre,
		Telefono:   req.Telefono,
		Ciudad:     req.Ciudad,
		Distrito:   req.Distrito,
		Bio:        req.Bio,
		FotoPerfil: req.FotoPerfil,
	}

	if err := h.useCase.Update(c.Request.Context(), &usuario); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Obtener usuario actualizado para devolver perfil completo
	updated, _ := h.useCase.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, dto.ToUsuarioPublicoDTO(*updated))
}
