package handlers

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"mascotas/internal/application/usecase"

	"github.com/gin-gonic/gin"
)

type IAHandler struct {
	useCase usecase.IAUseCase
}

func NewIAHandler(uc usecase.IAUseCase) *IAHandler {
	return &IAHandler{useCase: uc}
}

type compararIARequest struct {
	ImageURL        string   `json:"image_url"`
	IDEspecie       *string  `json:"id_especie"`
	Estados         []int    `json:"estados"`
	Lat             *float64 `json:"lat"`
	Lng             *float64 `json:"lng"`
	RadioKm         *float64 `json:"radio_km"`
	Limite          int      `json:"limite"`
	UmbralSimilitud float64  `json:"umbral_similitud"`
	UsarVLM         bool     `json:"usar_vlm"`
	Modelo          string   `json:"modelo"`
}

type indexarPendientesRequest struct {
	Modelo string `json:"modelo"`
	Limite int    `json:"limite"`
}

// Comparar godoc
// @Summary      Buscar mascotas parecidas por foto (IA)
// @Description  Acepta application/json (image_url) o multipart/form-data (campo image) y devuelve coincidencias ordenadas por similitud visual (pgvector + filtros SQL/PostGIS + Etapa 2 VLM opcional)
// @Tags         ia
// @Accept       json,mpfd
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  usecase.CompararMascotaOutput
// @Router       /api/v1/ia/comparar [post]
func (h *IAHandler) Comparar(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	input := usecase.CompararMascotaInput{
		IDUsuario:       idUsuario,
		Limite:          10,
		UmbralSimilitud: 0.30,
	}

	contentType := strings.ToLower(c.GetHeader("Content-Type"))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		file, header, err := c.Request.FormFile("image")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "falta el campo multipart 'image'"})
			return
		}
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, 10*1024*1024+1))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no se pudo leer la imagen"})
			return
		}
		if len(data) > 10*1024*1024 {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "la imagen excede el límite de 10 MB"})
			return
		}
		input.ImageBytes = data
		input.ImageFilename = header.Filename
		input.ImageMime = header.Header.Get("Content-Type")

		if v := strings.TrimSpace(c.PostForm("id_especie")); v != "" {
			input.IDEspecie = &v
		}
		if v := strings.TrimSpace(c.PostForm("estados")); v != "" {
			for _, part := range strings.Split(v, ",") {
				if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
					input.Estados = append(input.Estados, n)
				}
			}
		}
		if v, err := strconv.ParseFloat(c.PostForm("lat"), 64); err == nil {
			input.Lat = &v
		}
		if v, err := strconv.ParseFloat(c.PostForm("lng"), 64); err == nil {
			input.Lng = &v
		}
		if v, err := strconv.ParseFloat(c.PostForm("radio_km"), 64); err == nil {
			input.RadioKm = &v
		}
		if v, err := strconv.Atoi(c.PostForm("limite")); err == nil && v > 0 {
			input.Limite = v
		}
		if v, err := strconv.ParseFloat(c.PostForm("umbral_similitud"), 64); err == nil && v > 0 {
			input.UmbralSimilitud = v
		}
		if v := strings.ToLower(strings.TrimSpace(c.PostForm("usar_vlm"))); v == "1" || v == "true" {
			input.UsarVLM = true
		}
		input.Modelo = strings.TrimSpace(c.PostForm("modelo"))
	} else {
		var req compararIARequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido: " + err.Error()})
			return
		}
		input.ImageURL = req.ImageURL
		input.IDEspecie = req.IDEspecie
		input.Estados = req.Estados
		input.Lat = req.Lat
		input.Lng = req.Lng
		input.RadioKm = req.RadioKm
		if req.Limite > 0 {
			input.Limite = req.Limite
		}
		if req.UmbralSimilitud > 0 {
			input.UmbralSimilitud = req.UmbralSimilitud
		}
		input.UsarVLM = req.UsarVLM
		input.Modelo = strings.TrimSpace(req.Modelo)
	}

	res, err := h.useCase.CompararMascota(c.Request.Context(), input)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetCuota godoc
// @Summary      Obtener cuota de búsquedas por IA del usuario
// @Tags         ia
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  entity.LimiteComparacionUsuario
// @Router       /api/v1/ia/cuota [get]
func (h *IAHandler) GetCuota(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	cuota, err := h.useCase.ObtenerCuota(c.Request.Context(), idUsuario)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, cuota)
}

// GetHistorial godoc
// @Summary      Historial de búsquedas por IA del usuario
// @Tags         ia
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   entity.IntentoComparacion
// @Router       /api/v1/ia/historial [get]
func (h *IAHandler) GetHistorial(c *gin.Context) {
	idUsuario := c.GetString("id_usuario")
	if idUsuario == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no autenticado"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	intentos, err := h.useCase.ListarHistorial(c.Request.Context(), idUsuario, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, intentos)
}

// IndexarPendientes godoc
// @Summary      Indexar imágenes de reportes antiguos sin embedding (Admin)
// @Tags         ia
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  usecase.IndexarPendientesOutput
// @Router       /api/v1/ia/indexar-pendientes [post]
func (h *IAHandler) IndexarPendientes(c *gin.Context) {
	var req indexarPendientesRequest
	_ = c.ShouldBindJSON(&req)
	if req.Limite <= 0 {
		req.Limite = 50
	}

	res, err := h.useCase.IndexarPendientes(c.Request.Context(), req.Modelo, req.Limite)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *IAHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrIAImagenRequerida):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrIACuotaAgotada):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	case errors.Is(err, usecase.ErrIANoConfigurada):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
