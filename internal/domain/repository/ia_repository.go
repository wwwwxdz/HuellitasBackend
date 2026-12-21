package repository

import (
	"context"
	"mascotas/internal/domain/entity"
)

// BusquedaIAFiltros define los filtros híbridos SQL/PostGIS aplicados junto a pgvector.
type BusquedaIAFiltros struct {
	Limite          int
	UmbralSimilitud float64
	IDEspecie       *string
	Estados         []int
	Lat             *float64
	Lng             *float64
	RadioKm         *float64
}

// CoincidenciaIARaw representa una fila devuelta por fn_buscar_coincidencias_ia.
type CoincidenciaIARaw struct {
	IDReporteMascota string   `gorm:"column:id_reporte_mascota" json:"id_reporte_mascota"`
	IDImagenMascota  string   `gorm:"column:id_imagen_mascota" json:"id_imagen_mascota"`
	URLImagen        string   `gorm:"column:url_imagen" json:"url_imagen"`
	NombreMascota    string   `gorm:"column:nombre_mascota" json:"nombre_mascota"`
	Estado           int      `gorm:"column:estado" json:"estado"`
	IDEspecie        string   `gorm:"column:id_especie" json:"id_especie"`
	Departamento     string   `gorm:"column:departamento" json:"departamento"`
	Distrito         string   `gorm:"column:distrito" json:"distrito"`
	DistanciaKm      *float64 `gorm:"column:distancia_km" json:"distancia_km,omitempty"`
	Similitud        float64  `gorm:"column:similitud" json:"similitud"`
}

// IARepository gestiona embeddings en imagen_mascota, búsqueda vectorial, cuotas e historial IA.
type IARepository interface {
	ActualizarEmbeddingImagen(ctx context.Context, idImagen string, embedding []float32, modelo string) error
	ObtenerImagenesSinEmbedding(ctx context.Context, modelo string, limit int) ([]entity.ImagenMascota, error)
	BuscarCoincidencias(ctx context.Context, embedding []float32, filtros BusquedaIAFiltros) ([]CoincidenciaIARaw, error)

	ObtenerOCrearLimite(ctx context.Context, idUsuario string) (*entity.LimiteComparacionUsuario, error)
	IncrementarIntentosUsados(ctx context.Context, idUsuario string) error

	CrearIntento(ctx context.Context, intento *entity.IntentoComparacion) error
	ActualizarEstadoIntento(ctx context.Context, idIntento, estado string) error
	GuardarCoincidencias(ctx context.Context, coincidencias []entity.CoincidenciaComparacion) error
	ListarIntentosUsuario(ctx context.Context, idUsuario string, limit int) ([]entity.IntentoComparacion, error)
}
