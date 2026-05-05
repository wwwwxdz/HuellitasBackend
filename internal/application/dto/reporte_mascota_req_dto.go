package dto

// CreateReporteMascotaRequest define los campos necesarios para crear un nuevo reporte.
type CreateReporteMascotaRequest struct {
	IDUsuario                 string  `json:"id_usuario" binding:"required"`
	Tipo                      string  `json:"tipo" binding:"required" example:"perro"`
	Estado                    int     `json:"estado" binding:"required,oneof=1 2 3 4" example:"2"` // 1=encontrado 2=perdido 3=avistado 4=reunido
	Raza                      string  `json:"raza" example:"Labrador"`
	Nombre                    string  `json:"nombre" example:"Fido"`
	Sexo                      string  `json:"sexo" example:"M"`
	Tamanio                   string  `json:"tamanio" example:"grande"`
	Color                     string  `json:"color" example:"dorado"`
	ColorSecundario           string  `json:"color_secundario" example:"blanco"`
	Pelo                      string  `json:"pelo" example:"corto"`
	CaracteristicasEspeciales string  `json:"caracteristicas_especiales" example:"mancha en la oreja"`
	Descripcion               string  `json:"descripcion" example:"Se perdió cerca del parque"`
	Latitud                   float64 `json:"latitud" example:"-12.046374"`
	Longitud                  float64 `json:"longitud" example:"-77.042793"`
	Radio                     float64 `json:"radio" example:"500.0"`
	FechaAvistamiento         string  `json:"fecha_avistamiento" example:"2024-04-08"`
	HoraAvistamiento          string  `json:"hora_avistamiento" example:"14:30"`
	Ubicacion                 string  `json:"ubicacion" example:"Miraflores, Lima"`
	Departamento              string  `json:"departamento"`
	Provincia                 string  `json:"provincia"`
	Distrito                  string  `json:"distrito"`
	Imagenes                  []string `json:"imagenes"`
}

// UpdateReporteMascotaRequest define los campos que se pueden actualizar en un reporte.
type UpdateReporteMascotaRequest struct {
	IDUsuario                 string  `json:"id_usuario"`
	Tipo                      string  `json:"tipo" example:"perro"`
	Raza                      string  `json:"raza" example:"Labrador"`
	Nombre                    string  `json:"nombre" example:"Fido"`
	Sexo                      string  `json:"sexo" example:"M"`
	Tamanio                   string  `json:"tamanio" example:"grande"`
	Color                     string  `json:"color" example:"dorado"`
	ColorSecundario           string  `json:"color_secundario" example:"blanco"`
	Pelo                      string  `json:"pelo" example:"corto"`
	CaracteristicasEspeciales string  `json:"caracteristicas_especiales" example:"mancha en la oreja"`
	Descripcion               string  `json:"descripcion" example:"Se alcanzó a ver por el mercado"`
	Estado                    int     `json:"estado" example:"2"` // 1=encontrado 2=perdido 3=avistado 4=reunido
	Latitud                   float64 `json:"latitud" example:"-12.046374"`
	Longitud                  float64 `json:"longitud" example:"-77.042793"`
	Radio                     float64 `json:"radio" example:"500.0"`
	FechaAvistamiento         string  `json:"fecha_avistamiento" example:"2024-04-08"`
	HoraAvistamiento          string  `json:"hora_avistamiento" example:"14:30"`
	EstaArchivado             *bool   `json:"esta_archivado" example:"false"`
	Ubicacion                 string  `json:"ubicacion" example:"Miraflores, Lima"`
	Departamento              string  `json:"departamento"`
	Provincia                 string  `json:"provincia"`
	Distrito                  string  `json:"distrito"`
	Imagenes                  []string `json:"imagenes"`
}
