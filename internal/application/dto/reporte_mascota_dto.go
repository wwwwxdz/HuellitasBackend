package dto

import "time"

type ReporteMascotaDTO struct {
	IDReporteMascota          string             `json:"id_reporte_mascota"`
	IDUsuario                 string             `json:"id_usuario"`
	IDChat                    *string            `json:"id_chat,omitempty"`
	Tipo                      string             `json:"tipo"`
	Raza                      string             `json:"raza"`
	IDRaza                    string             `json:"id_raza"`
	IDEspecie                 string             `json:"id_especie"`
	IDTamanio                 *string            `json:"id_tamanio,omitempty"`
	IDPelaje                  *string            `json:"id_pelaje,omitempty"`
	Nombre                    string             `json:"nombre"`
	Caracteristicas           interface{}        `json:"caracteristicas"`
	Descripcion               string             `json:"descripcion"`
	Estado                    int                `json:"estado"` // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion
	Latitud                   float64            `json:"latitud"`
	Longitud                  float64            `json:"longitud"`
	FechaAvistamiento         string             `json:"fecha_avistamiento"`
	HoraAvistamiento          string             `json:"hora_avistamiento"`
	EstaArchivado             bool               `json:"esta_archivado"`
	CreadoEn                  time.Time          `json:"creado_en"`
	ActualizadoEn             time.Time          `json:"actualizado_en"`
	Ubicacion                 string             `json:"ubicacion"`
	Departamento              string             `json:"departamento"`
	Provincia                 string             `json:"provincia"`
	Distrito                  string             `json:"distrito"`
	ImagenPrincipal           *ImagenMascotaDTO       `json:"imagen_principal,omitempty"`
	Usuario                   UsuarioPublicoDTO       `json:"usuario"`
	Organizacion              *OrganizacionResumenDTO `json:"organizacion,omitempty"`
	Chat                      *ChatDTO                `json:"chat,omitempty"`
	Imagenes                  []ImagenMascotaDTO `json:"imagenes"`
	TotalComentarios          int                `json:"total_comentarios"`
	TotalLikes                int                `json:"total_likes"`
	LikedPorUsuario           bool               `json:"liked_por_usuario"`
	CompartidoPorID     *string            `json:"compartido_por_id,omitempty"`
	CompartidoPorNombre *string            `json:"compartido_por_nombre,omitempty"`
	CreadoEnFeed        time.Time          `json:"creado_en_feed,omitempty"`
	EstaCompartido      bool               `json:"esta_compartido"`
	TotalCompartidos    int                `json:"total_compartidos"`
	Collar                    *bool              `json:"collar"`
	CollarColor               *string            `json:"collar_color"`
	Recompensa                *bool              `json:"recompensa"`
	MontoRecompensa           float64            `json:"monto_recompensa"`
	HistoriaReencuentro       string             `json:"historia_reencuentro,omitempty"`
	FotoReencuentro           string             `json:"foto_reencuentro,omitempty"`
	ReunidoEn                 *time.Time         `json:"reunido_en,omitempty"`
	ReunidoConAyudaApp        bool               `json:"reunido_con_ayuda_app,omitempty"`
	IDUsuarioAyudante         *string            `json:"id_usuario_ayudante,omitempty"`
	IDAvistamientoClave       *string            `json:"id_avistamiento_clave,omitempty"`
}

type ReporteMascotaSimplificadoDTO struct {
	IDReporteMascota  string            `json:"id_reporte_mascota"`
	Nombre            string            `json:"nombre"`
	Tipo              string            `json:"tipo"`
	Raza              string            `json:"raza"`
	IDEspecie         string            `json:"id_especie"`
	IDRaza            string            `json:"id_raza"`
	IDTamanio         *string           `json:"id_tamanio,omitempty"`
	IDPelaje          *string           `json:"id_pelaje,omitempty"`
	Estado            int               `json:"estado"`
	Ubicacion         string            `json:"ubicacion"`
	Departamento      string            `json:"departamento"`
	Provincia         string            `json:"provincia"`
	Distrito          string            `json:"distrito"`
	Descripcion       string            `json:"descripcion"`
	CreadoEn          time.Time         `json:"creado_en"`
	Latitud           float64           `json:"latitud"`
	Longitud          float64           `json:"longitud"`
	ImagenPrincipal   *ImagenMascotaDTO       `json:"imagen_principal,omitempty"`
	Usuario           UsuarioResumenDTO       `json:"usuario"`
	Organizacion      *OrganizacionResumenDTO `json:"organizacion,omitempty"`
	Imagenes          []ImagenMascotaDTO      `json:"imagenes"`
	TotalComentarios  int               `json:"total_comentarios"`
	TotalLikes        int               `json:"total_likes"`
	LikedPorUsuario   bool              `json:"liked_por_usuario"`
	CompartidoPorID     *string            `json:"compartido_por_id,omitempty"`
	CompartidoPorNombre *string            `json:"compartido_por_nombre,omitempty"`
	CreadoEnFeed        time.Time          `json:"creado_en_feed,omitempty"`
	EstaCompartido      bool               `json:"esta_compartido"`
	TotalCompartidos    int                `json:"total_compartidos"`
	Collar                    *bool              `json:"collar"`
	CollarColor               *string            `json:"collar_color"`
	Recompensa                *bool              `json:"recompensa"`
	MontoRecompensa           float64            `json:"monto_recompensa"`
	Caracteristicas           interface{}        `json:"caracteristicas"`
	HistoriaReencuentro       string             `json:"historia_reencuentro,omitempty"`
	FotoReencuentro           string             `json:"foto_reencuentro,omitempty"`
	ReunidoEn                 *time.Time         `json:"reunido_en,omitempty"`
	ReunidoConAyudaApp        bool               `json:"reunido_con_ayuda_app,omitempty"`
}

type ReporteMascotaPuntoMapaDTO struct {
	IDReporteMascota string  `json:"id_reporte_mascota"`
	Nombre           string  `json:"nombre"`
	Estado           int     `json:"estado"`
	Latitud          float64 `json:"latitud"`
	Longitud         float64 `json:"longitud"`
	IDEspecie        string  `json:"id_especie"`
	FotoPrincipal    string  `json:"foto_principal"`
}

// ReporteMascotaCardDTO contiene únicamente los datos necesarios para renderizar la tarjeta pet-card.
type ReporteMascotaCardDTO struct {
	IDReporteMascota    string    `json:"id_reporte_mascota"`
	Nombre              string    `json:"nombre"`
	Tipo                string    `json:"tipo"`
	Estado              int       `json:"estado"`
	Sexo                string    `json:"sexo,omitempty"`
	CondicionEncontrado string    `json:"condicion_encontrado,omitempty"`
	CreadoEn            time.Time  `json:"creado_en"`
	ReunidoEn           *time.Time `json:"reunido_en,omitempty"`
	Ubicacion           string     `json:"ubicacion"`
	Distrito            string    `json:"distrito"`
	Departamento        string    `json:"departamento"`
	Recompensa          *bool              `json:"recompensa"`
	MontoRecompensa     float64            `json:"monto_recompensa"`
	Imagenes            []string                `json:"imagenes"`
	Usuario             *UsuarioResumenDTO      `json:"usuario,omitempty"`
	Organizacion        *OrganizacionResumenDTO `json:"organizacion,omitempty"`
}

// ReporteMascotaFeedDTO contiene únicamente los datos necesarios para la tarjeta social del feed móvil y perfil web.
type ReporteMascotaFeedDTO struct {
	IDReporteMascota    string            `json:"id_reporte_mascota"`
	Nombre              string            `json:"nombre"`
	Tipo                string            `json:"tipo,omitempty"`
	Raza                string            `json:"raza,omitempty"`
	Estado              int               `json:"estado"`
	Ubicacion           string            `json:"ubicacion,omitempty"`
	Provincia           string            `json:"provincia,omitempty"`
	Distrito            string            `json:"distrito,omitempty"`
	Descripcion         string            `json:"descripcion,omitempty"`
	CreadoEn            time.Time         `json:"creado_en"`
	ReunidoEn           *time.Time        `json:"reunido_en,omitempty"`
	Usuario             UsuarioResumenDTO       `json:"usuario"`
	Organizacion        *OrganizacionResumenDTO `json:"organizacion,omitempty"`
	Imagenes            []string                `json:"imagenes"`
	TotalLikes          int               `json:"total_likes"`
	LikedPorUsuario     bool              `json:"liked_por_usuario"`
	TotalComentarios    int               `json:"total_comentarios"`
	TotalCompartidos    int               `json:"total_compartidos"`
	EstaCompartido      bool              `json:"esta_compartido"`
	CompartidoPorID     *string           `json:"compartido_por_id,omitempty"`
	CompartidoPorNombre *string           `json:"compartido_por_nombre,omitempty"`
	Collar              bool              `json:"collar,omitempty"`
	CollarColor         string            `json:"collar_color,omitempty"`
	Recompensa          bool              `json:"recompensa,omitempty"`
	MontoRecompensa     float64           `json:"monto_recompensa,omitempty"`
}
