package handlers

import (
	"context"
	"net/http"

	"mascotas/internal/domain/repository"

	"github.com/gin-gonic/gin"
)

// FacebookAutoPublishController define el contrato para consultar y alternar la autopublicación en Facebook.
type FacebookAutoPublishController interface {
	IsAutoPublishEnabled() bool
	SetAutoPublishEnabled(ctx context.Context, enabled bool) error
}

type SystemConfigHandler struct {
	fbController FacebookAutoPublishController
	userRepo     repository.UsuarioRepository
}

func NewSystemConfigHandler(fbController FacebookAutoPublishController, userRepo repository.UsuarioRepository) *SystemConfigHandler {
	return &SystemConfigHandler{
		fbController: fbController,
		userRepo:     userRepo,
	}
}

// GetFacebookAutoPublish devuelve si la autopublicación de reportes en Facebook está activa.
func (h *SystemConfigHandler) GetFacebookAutoPublish(c *gin.Context) {
	enabled := false
	if h.fbController != nil {
		enabled = h.fbController.IsAutoPublishEnabled()
	}
	c.JSON(http.StatusOK, gin.H{
		"facebook_auto_publish": enabled,
	})
}

// UpdateFacebookAutoPublish actualiza el estado booleano de autopublicación en Facebook (solo admin/moderador).
func (h *SystemConfigHandler) UpdateFacebookAutoPublish(c *gin.Context) {
	idUsuario, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	usuario, err := h.userRepo.GetForAuth(c.Request.Context(), idUsuario.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "usuario no encontrado"})
		return
	}

	isStaff := usuario.Role != nil && (usuario.Role.Slug == "admin" || usuario.Role.Slug == "moderator")
	if !isStaff {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo administradores o moderadores pueden modificar esta configuración"})
		return
	}

	var req struct {
		FacebookAutoPublish *bool `json:"facebook_auto_publish"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.FacebookAutoPublish == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "el campo booleano 'facebook_auto_publish' es requerido"})
		return
	}

	if h.fbController == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "servicio de Facebook no disponible"})
		return
	}

	if err := h.fbController.SetAutoPublishEnabled(c.Request.Context(), *req.FacebookAutoPublish); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no se pudo guardar la configuración"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"facebook_auto_publish": *req.FacebookAutoPublish,
	})
}
