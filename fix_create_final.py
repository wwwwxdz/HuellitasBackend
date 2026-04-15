import re

path = r'a:\Descargas\Huellitas\internal\infrastructure\http\handlers\mascota_handler.go'
with open(path, 'r', encoding='utf-8') as f:
    content = f.read()

# Buscamos desde el inicio de Create hasta el inicio de GetAll
pattern = r'func \(h \*ReporteMascotaHandler\) Create\(c \*gin\.Context\) \{.*?// GetAll'
new_block = '''func (h *ReporteMascotaHandler) Create(c *gin.Context) {
	var req dto.CreateReporteMascotaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mapear DTO a Entidad
	reporte := entity.ReporteMascota{
		IDUsuario:                 req.IDUsuario,
		Tipo:                      req.Tipo,
		Estado:                    req.Estado,
		Raza:                      req.Raza,
		Nombre:                    req.Nombre,
		Sexo:                      req.Sexo,
		Tamanio:                    req.Tamanio,
		Color:                     req.Color,
		ColorSecundario:           req.ColorSecundario,
		Pelo:                      req.Pelo,
		CaracteristicasEspeciales: req.CaracteristicasEspeciales,
		Descripcion:               req.Descripcion,
		Latitud:                   req.Latitud,
		Longitud:                  req.Longitud,
		FechaAvistamiento:         req.FechaAvistamiento,
		HoraAvistamiento:          req.HoraAvistamiento,
		Ubicacion:                 req.Ubicacion,
	}

	reporte.Imagenes = make([]entity.ImagenMascota, len(req.Imagenes))
	for i, url := range req.Imagenes {
		reporte.Imagenes[i] = entity.ImagenMascota{
			URL:         url,
			EsPrincipal: i == 0,
		}
	}

	if err := h.useCase.Create(c.Request.Context(), &reporte); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Recargar el reporte para traer todas las relaciones (Usuario, Imagenes, etc.)
	// y devolver la misma estructura que GetByID
	reporteRecargado, err := h.useCase.GetByID(c.Request.Context(), reporte.IDReporteMascota)
	if err == nil {
		c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(*reporteRecargado))
		return
	}
	
	// Si falla la recarga, devolvemos lo que tenemos
	c.JSON(http.StatusCreated, dto.ToReporteMascotaDTO(reporte))
}

// GetAll'''

content = re.sub(pattern, new_block, content, flags=re.DOTALL)

with open(path, 'w', encoding='utf-8') as f:
    f.write(content)
