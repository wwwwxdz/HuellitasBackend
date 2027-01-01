package repository

import (
	"context"
	"time"

	"mascotas/internal/domain/entity"
)

type ReporteFiltros struct {
	Search          string  // busca en nombre
	Estado          int     // 1=encontrado 2=perdido 3=avistado 4=reunido 5=adopcion (0=todos)
	Ubicacion       string  // busca en ubicacion
	Departamento    string  // busca en departamento
	Provincia       string  // busca en provincia
	Distrito        string  // busca en distrito
	IDEspecie       string  // id de la especie
	IDRaza          string  // id de la raza
	IDUsuario       string  // filtrar por usuario creador
	IDOrganizacion  string  // filtrar por organización aliada creadora
	IDUsuarioActual string  // para saber si el usuario actual dio like
	IDUsuarioLike   string  // filtrar por usuario que dio like
	StartDate       string  // YYYY-MM-DD
	EndDate         string  // YYYY-MM-DD
	Latitud         float64 // Centro de búsqueda: Latitud
	Longitud        float64 // Centro de búsqueda: Longitud
	Radio           float64 // Radio en kilómetros
	OrderBy         string  // 'desc' = más recientes (default), 'asc' = más antiguos
	Page            int     // página (default 1)
	Limit           int     // cantidad por página (default 12)
}

type ReportStats struct {
	Total       int64
	Perdidos    int64
	Encontrados int64
	Avistados   int64
	Reunidos    int64
	Adopciones  int64
}

type ImpactoRescateStats struct {
	ReportadasPeriodo   int64   `json:"ReportadasPeriodo"`
	ReportadasTendencia float64 `json:"ReportadasTendencia"`
	ReunidasPeriodo     int64   `json:"ReunidasPeriodo"`
	ReunidasTendencia   float64 `json:"ReunidasTendencia"`
	TasaExito           float64 `json:"TasaExito"`
	TasaExitoTendencia  float64 `json:"TasaExitoTendencia"`
	MttrMedianaDias     float64 `json:"MttrMedianaDias"`
	MttrPromedioDias    float64 `json:"MttrPromedioDias"`
	MttrP90Dias         float64 `json:"MttrP90Dias"`
	MttrTendenciaDias   float64 `json:"MttrTendenciaDias"`
}

type AdminDashboardStats struct {
	TotalUsuarios      int64
	UsuariosActivos24h int64
	TotalReportes      int64
	ReportesHoy        int64
	MascotasReunidas   int64
	EspeciesPopulares  map[string]int64
	ReportesPorEstado  map[string]int64
	ImpactoRescate     *ImpactoRescateStats `json:"ImpactoRescate,omitempty"`
}

type RankingReporteItem struct {
	IDReporteMascota string    `gorm:"column:id_reporte_mascota" json:"id_reporte_mascota"`
	Nombre           string    `gorm:"column:nombre" json:"nombre"`
	Estado           int       `gorm:"column:estado" json:"estado"`
	Tipo             string    `gorm:"column:tipo" json:"tipo"`
	Raza             string    `gorm:"column:raza" json:"raza"`
	Direccion        string    `gorm:"column:direccion" json:"direccion"`
	Distrito         string    `gorm:"column:distrito" json:"distrito"`
	Departamento     string    `gorm:"column:departamento" json:"departamento"`
	ImagenURL        string    `gorm:"column:imagen_url" json:"imagen_url"`
	CreadoEn         time.Time `gorm:"column:creado_en" json:"creado_en"`
	ValorPeriodo     int64     `gorm:"column:valor_periodo" json:"valor_periodo"`
	TotalVistas      int64     `gorm:"column:total_vistas" json:"total_vistas"`
	TotalComentarios int64     `gorm:"column:total_comentarios" json:"total_comentarios"`
	TotalLikes       int64     `gorm:"column:total_likes" json:"total_likes"`
	TotalCompartidos int64     `gorm:"column:total_compartidos" json:"total_compartidos"`
}

// ReporteRecordatorioCandidato contiene los datos mínimos para enviar un recordatorio de reporte antiguo.
type ReporteRecordatorioCandidato struct {
	IDReporteMascota  string    `gorm:"column:id_reporte_mascota"`
	IDUsuario         string    `gorm:"column:id_usuario"`
	UsuarioNombre     string    `gorm:"column:usuario_nombre"`
	UsuarioEmail      string    `gorm:"column:usuario_email"`
	NombreMascota     string    `gorm:"column:nombre_mascota"`
	Estado            int       `gorm:"column:estado"`
	RecordatorioNivel int       `gorm:"column:recordatorio_nivel"`
	FechaReferencia   time.Time `gorm:"column:fecha_referencia"`
}

// ReencuentroDatos agrupa los campos persistidos al marcar un reporte como reunido.
type ReencuentroDatos struct {
	HistoriaReencuentro string
	FotoReencuentro     string
	ReunidoConAyudaApp  bool
	IDUsuarioAyudante   *string
	IDAvistamientoClave *string
}

type ReporteMascotaRepository interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	FindAll(ctx context.Context, filtros ReporteFiltros) ([]entity.ReporteMascota, int64, error)
	FindByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	FindBasicByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	GetStats(ctx context.Context) (*ReportStats, error)
	GetDashboardStats(ctx context.Context) (*AdminDashboardStats, error)
	GetRanking(ctx context.Context, metrica string, periodo string, limit int) ([]RankingReporteItem, error)
	RegistrarVista(ctx context.Context, id string) (int64, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota) error
	Delete(ctx context.Context, id string) error
	DeleteBulk(ctx context.Context, ids []string) error
	HardDelete(ctx context.Context, id string) error
	HardDeleteBulk(ctx context.Context, ids []string) error
	GetImageURLsByReportIDs(ctx context.Context, ids []string) ([]string, error)
	IncrementarComentarios(ctx context.Context, id string) error
	DecrementarComentarios(ctx context.Context, id string) error
	IncrementarLikes(ctx context.Context, id string) error
	DecrementarLikes(ctx context.Context, id string) error
	GetMapPoints(ctx context.Context, filtros ReporteFiltros) ([]entity.ReporteMascota, error)
	FindPendientesRecordatorio(ctx context.Context, limit int) ([]ReporteRecordatorioCandidato, error)
	MarcarRecordatorioEnviado(ctx context.Context, idReporte string, nuevoNivel int) (bool, error)
	MarcarReunido(ctx context.Context, idReporte string, datos ReencuentroDatos) error
}
