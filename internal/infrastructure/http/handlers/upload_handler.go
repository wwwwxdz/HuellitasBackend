package handlers

import (
	"mascotas/internal/infrastructure/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadHandler expone endpoints para firmas seguras de carga de archivos.
type UploadHandler struct {
	cloudinary *service.CloudinaryService
}

func NewUploadHandler(cloudinary *service.CloudinaryService) *UploadHandler {
	return &UploadHandler{cloudinary: cloudinary}
}

type cloudinarySignatureRequest struct {
	Folder string `json:"folder"`
}

// GetCloudinarySignature godoc
// @Summary      Generar firma para subida segura a Cloudinary
// @Description  Genera una firma SHA-1 temporal para subir imágenes directamente a Cloudinary sin depender de un upload_preset público
// @Tags         uploads
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      cloudinarySignatureRequest  false  "Carpeta destino dentro de huellitas/"
// @Success      200   {object}  service.CloudinaryUploadSignature
// @Failure      503   {object}  map[string]string
// @Router       /uploads/cloudinary-signature [post]
func (h *UploadHandler) GetCloudinarySignature(c *gin.Context) {
	if h.cloudinary == nil || !h.cloudinary.IsConfigured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "firma de Cloudinary no configurada en el servidor"})
		return
	}

	var req cloudinarySignatureRequest
	_ = c.ShouldBindJSON(&req)

	sig, err := h.cloudinary.GenerateUploadSignature(req.Folder)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sig)
}
