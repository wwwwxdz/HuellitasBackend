package dto

// CreateReporteMascotaRequest define los campos necesarios para crear un nuevo reporte.
type CreateReporteMascotaRequest struct {
	IDReporteMascota          *string `json:"id_reporte_mascota,omitempty"`
	IDUsuario                 string  `json:"id_usuario" binding:"required"`
	IDEspecie                 string  `json:"id_especie" binding:"required"`
	Estado                    int     `json:"estado" binding:"required,oneof=1 2 3 4 5" example:"2"` // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion
	IDRaza                    string  `json:"id_raza" binding:"required"`
	IDTamanio                 *string `json:"id_tamanio,omitempty"`
	IDPelaje                  *string `json:"id_pelaje,omitempty"`
	Nombre                    string                 `json:"nombre" example:"Fido"`
	Caracteristicas           map[string]interface{} `json:"caracteristicas" binding:"required"` // JSONB dinámico. Opcional si estado=1 (encontrado): condicion_encontrado ("deambulando" | "abandonado" | "en_riesgo" | "no_identificado" | "fallecido")
	Descripcion               string                 `json:"descripcion" example:"Se perdió cerca del parque"`
	Latitud                   float64 `json:"latitud" example:"-12.046374"`
	Longitud                  float64 `json:"longitud" example:"-77.042793"`
	Radio                     float64 `json:"radio" example:"500.0"`
	FechaAvistamiento         string  `json:"fecha_avistamiento" example:"2024-04-08"`
	HoraAvistamiento          string  `json:"hora_avistamiento" example:"14:30"`
	Ubicacion                 string  `json:"ubicacion" example:"Miraflores, Lima"`
	Direccion                 string  `json:"direccion"`
	Departamento              string  `json:"departamento"`
	Provincia                 string  `json:"provincia"`
	Distrito                  string  `json:"distrito"`
	Imagenes                  []string `json:"imagenes"`
	Collar                    *bool    `json:"collar"`
	CollarColor               *string  `json:"collar_color"`
	Recompensa                *bool    `json:"recompensa"`
	MontoRecompensa           float64  `json:"monto_recompensa"`
}

// UpdateReporteMascotaRequest define los campos que se pueden actualizar en un reporte.
type UpdateReporteMascotaRequest struct {
	IDUsuario                 string  `json:"id_usuario"`
	IDEspecie                 string  `json:"id_especie"`
	IDRaza                    string  `json:"id_raza"`
	IDTamanio                 *string `json:"id_tamanio,omitempty"`
	IDPelaje                  *string `json:"id_pelaje,omitempty"`
	Nombre                    string                 `json:"nombre" example:"Fido"`
	Caracteristicas           map[string]interface{} `json:"caracteristicas"` // JSONB dinámico. Opcional si estado=1 (encontrado): condicion_encontrado ("deambulando" | "abandonado" | "en_riesgo" | "no_identificado" | "fallecido"). Si estado!=1 se elimina.
	Descripcion               string                 `json:"descripcion" example:"Se alcanzó a ver por el mercado"`
	Estado                    int     `json:"estado" example:"2"` // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion
	Latitud                   float64 `json:"latitud" example:"-12.046374"`
	Longitud                  float64 `json:"longitud" example:"-77.042793"`
	Radio                     float64 `json:"radio" example:"500.0"`
	FechaAvistamiento         string  `json:"fecha_avistamiento" example:"2024-04-08"`
	HoraAvistamiento          string  `json:"hora_avistamiento" example:"14:30"`
	EstaArchivado             *bool   `json:"esta_archivado" example:"false"`
	Ubicacion                 string  `json:"ubicacion" example:"Miraflores, Lima"`
	Direccion                 string  `json:"direccion"`
	Departamento              string  `json:"departamento"`
	Provincia                 string  `json:"provincia"`
	Distrito                  string  `json:"distrito"`
	Imagenes                  []string `json:"imagenes"`
	Collar                    *bool    `json:"collar"`
	CollarColor               *string  `json:"collar_color"`
	Recompensa                *bool    `json:"recompensa"`
	MontoRecompensa           float64  `json:"monto_recompensa"`
}

// MarcarReunidoRequest define los datos opcionales al cerrar un caso como reunido.
type MarcarReunidoRequest struct {
	HistoriaReencuentro string  `json:"historia_reencuentro" example:"Lo encontramos gracias a un vecino que lo vio en el parque."`
	FotoReencuentro     string  `json:"foto_reencuentro" example:"https://res.cloudinary.com/.../reencuentro.jpg"`
	ReunidoConAyudaApp  bool    `json:"reunido_con_ayuda_app" example:"true"`
	IDUsuarioAyudante   *string `json:"id_usuario_ayudante,omitempty"`
	IDAvistamientoClave *string `json:"id_avistamiento_clave,omitempty"`
}
