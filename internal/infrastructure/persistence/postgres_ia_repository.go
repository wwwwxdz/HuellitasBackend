package persistence

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type postgresIARepository struct {
	db *gorm.DB
}

func NewPostgresIARepository(db *gorm.DB) repository.IARepository {
	return &postgresIARepository{db: db}
}

func formatPgVector(vec []float32) string {
	var sb strings.Builder
	sb.Grow(len(vec) * 10)
	sb.WriteByte('[')
	for i, v := range vec {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatFloat(float64(v), 'f', 6, 32))
	}
	sb.WriteByte(']')
	return sb.String()
}

func (r *postgresIARepository) ActualizarEmbeddingImagen(ctx context.Context, idImagen string, embedding []float32, modelo string) error {
	if len(embedding) == 0 {
		return fmt.Errorf("embedding vacío")
	}
	vecStr := formatPgVector(embedding)
	return r.db.WithContext(ctx).Exec(
		`UPDATE imagen_mascota
		 SET embedding = $1::vector, embedding_modelo = $2
		 WHERE id_imagen_mascota = $3`,
		vecStr, modelo, idImagen,
	).Error
}

func (r *postgresIARepository) ObtenerImagenesSinEmbedding(ctx context.Context, modelo string, limit int) ([]entity.ImagenMascota, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var imgs []entity.ImagenMascota
	query := r.db.WithContext(ctx).
		Table("imagen_mascota im").
		Select("im.id_imagen_mascota, im.id_reporte_mascota, im.url, im.es_principal, im.embedding_modelo, im.creado_en").
		Joins("JOIN reporte_mascotas r ON r.id_reporte_mascota = im.id_reporte_mascota").
		Where("r.eliminado = 0 AND im.url <> ''")

	if strings.TrimSpace(modelo) != "" {
		query = query.Where("(im.embedding IS NULL OR COALESCE(im.embedding_modelo, '') <> ?)", modelo)
	} else {
		query = query.Where("im.embedding IS NULL")
	}

	err := query.Order("im.creado_en DESC").Limit(limit).Scan(&imgs).Error
	return imgs, err
}

func (r *postgresIARepository) BuscarCoincidencias(ctx context.Context, embedding []float32, filtros repository.BusquedaIAFiltros) ([]repository.CoincidenciaIARaw, error) {
	if len(embedding) == 0 {
		return nil, fmt.Errorf("embedding vacío")
	}
	limite := filtros.Limite
	if limite <= 0 || limite > 50 {
		limite = 10
	}
	umbral := filtros.UmbralSimilitud
	if umbral <= 0 {
		umbral = 0.30
	}

	vecStr := formatPgVector(embedding)

	var estadosParam interface{}
	if len(filtros.Estados) > 0 {
		estados64 := make([]int64, len(filtros.Estados))
		for i, e := range filtros.Estados {
			estados64[i] = int64(e)
		}
		estadosParam = pq.Int64Array(estados64)
	}

	var rows []repository.CoincidenciaIARaw
	err := r.db.WithContext(ctx).Raw(
		`SELECT * FROM fn_buscar_coincidencias_ia($1::vector, $2, $3, $4, $5, $6, $7, $8)`,
		vecStr,
		limite,
		umbral,
		filtros.IDEspecie,
		estadosParam,
		filtros.Lat,
		filtros.Lng,
		filtros.RadioKm,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *postgresIARepository) ObtenerOCrearLimite(ctx context.Context, idUsuario string) (*entity.LimiteComparacionUsuario, error) {
	var lim entity.LimiteComparacionUsuario
	err := r.db.WithContext(ctx).
		Table("limite_comparacion_usuarios").
		Where("id_usuario = ?", idUsuario).
		First(&lim).Error

	if err == nil {
		return &lim, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	lim = entity.LimiteComparacionUsuario{
		IDLimiteComparacion: uuid.New().String(),
		IDUsuario:           idUsuario,
		IntentosUsados:      0,
		IntentosMaximos:     3,
		ActualizadoEn:       time.Now(),
	}
	if err := r.db.WithContext(ctx).Table("limite_comparacion_usuarios").Create(&lim).Error; err != nil {
		return nil, err
	}
	return &lim, nil
}

func (r *postgresIARepository) IncrementarIntentosUsados(ctx context.Context, idUsuario string) error {
	return r.db.WithContext(ctx).Exec(
		`UPDATE limite_comparacion_usuarios
		 SET intentos_usados = intentos_usados + 1, actualizado_en = NOW()
		 WHERE id_usuario = $1`,
		idUsuario,
	).Error
}

func (r *postgresIARepository) CrearIntento(ctx context.Context, intento *entity.IntentoComparacion) error {
	if intento.IDIntentoComparacion == "" {
		intento.IDIntentoComparacion = uuid.New().String()
	}
	if intento.CreadoEn.IsZero() {
		intento.CreadoEn = time.Now()
	}
	return r.db.WithContext(ctx).Table("intento_comparacions").Create(intento).Error
}

func (r *postgresIARepository) ActualizarEstadoIntento(ctx context.Context, idIntento, estado string) error {
	return r.db.WithContext(ctx).Exec(
		`UPDATE intento_comparacions SET estado = $1 WHERE id_intento_comparacion = $2`,
		estado, idIntento,
	).Error
}

func (r *postgresIARepository) GuardarCoincidencias(ctx context.Context, coincidencias []entity.CoincidenciaComparacion) error {
	if len(coincidencias) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Table("coincidencia_comparacions").Create(&coincidencias).Error
}

func (r *postgresIARepository) ListarIntentosUsuario(ctx context.Context, idUsuario string, limit int) ([]entity.IntentoComparacion, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var intentos []entity.IntentoComparacion
	err := r.db.WithContext(ctx).
		Table("intento_comparacions").
		Preload("Coincidencias").
		Where("id_usuario = ?", idUsuario).
		Order("creado_en DESC").
		Limit(limit).
		Find(&intentos).Error
	return intentos, err
}
