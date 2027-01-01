package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/service"

	"github.com/google/uuid"
)

var (
	ErrIANoConfigurada   = errors.New("el servicio de búsqueda por IA no está configurado")
	ErrIACuotaAgotada    = errors.New("alcanzaste el límite máximo de búsquedas por IA")
	ErrIAImagenRequerida = errors.New("debes proporcionar image_url o subir una imagen")
)

// CompararMascotaInput define la entrada para POST /api/v1/ia/comparar.
type CompararMascotaInput struct {
	IDUsuario       string
	ImageURL        string
	ImageBytes      []byte
	ImageFilename   string
	ImageMime       string
	IDEspecie       *string
	Estados         []int
	Lat             *float64
	Lng             *float64
	RadioKm         *float64
	Limite          int
	UmbralSimilitud float64
	UsarVLM         bool
	Modelo          string
}

// CoincidenciaIADTO representa un resultado enriquecido devuelto al frontend.
type CoincidenciaIADTO struct {
	IDReporteMascota string   `json:"id_reporte_mascota"`
	IDImagenMascota  string   `json:"id_imagen_mascota"`
	URLImagen        string   `json:"url_imagen"`
	NombreMascota    string   `json:"nombre_mascota"`
	Estado           int      `json:"estado"`
	IDEspecie        string   `json:"id_especie"`
	Departamento     string   `json:"departamento"`
	Distrito         string   `json:"distrito"`
	DistanciaKm      *float64 `json:"distancia_km,omitempty"`
	Coseno           float64  `json:"coseno"`
	SimilitudPct     float64  `json:"similitud_pct"`
	VLMProbabilidad  *float32 `json:"vlm_probabilidad,omitempty"`
	VLMFaceMatch     *float32 `json:"vlm_face_match,omitempty"`
	VLMCoatMatch     *float32 `json:"vlm_coat_match,omitempty"`
	VLMVeredicto     string   `json:"vlm_veredicto,omitempty"`
	VLMRazon         string   `json:"vlm_razon,omitempty"`
}

// CompararMascotaOutput es la respuesta completa de POST /api/v1/ia/comparar.
type CompararMascotaOutput struct {
	IDIntento      string              `json:"id_intento"`
	Modelo         string              `json:"modelo"`
	Dimension      int                 `json:"dimension"`
	ElapsedMs      int64               `json:"elapsed_ms"`
	VLMUsado       bool                `json:"vlm_usado"`
	IntentosUsados int                 `json:"intentos_usados"`
	IntentosMax    int                 `json:"intentos_maximos"`
	Coincidencias  []CoincidenciaIADTO `json:"coincidencias"`
}

// IndexarPendientesOutput resume el resultado de la indexación por lotes.
type IndexarPendientesOutput struct {
	Procesadas int    `json:"procesadas"`
	Exitosas   int    `json:"exitosas"`
	Fallidas   int    `json:"fallidas"`
	Modelo     string `json:"modelo"`
}

// IAUseCase orquesta la indexación de embeddings y la búsqueda visual híbrida.
type IAUseCase interface {
	IndexarReporte(ctx context.Context, reporte *entity.ReporteMascota) error
	CompararMascota(ctx context.Context, input CompararMascotaInput) (*CompararMascotaOutput, error)
	ObtenerCuota(ctx context.Context, idUsuario string) (*entity.LimiteComparacionUsuario, error)
	ListarHistorial(ctx context.Context, idUsuario string, limit int) ([]entity.IntentoComparacion, error)
	IndexarPendientes(ctx context.Context, modeloObjetivo string, limit int) (*IndexarPendientesOutput, error)
}

type iaUseCase struct {
	iaRepo      repository.IARepository
	usuarioRepo repository.UsuarioRepository
	iaService   *service.IAService
}

func NewIAUseCase(
	iaRepo repository.IARepository,
	usuarioRepo repository.UsuarioRepository,
	iaService *service.IAService,
) IAUseCase {
	return &iaUseCase{
		iaRepo:      iaRepo,
		usuarioRepo: usuarioRepo,
		iaService:   iaService,
	}
}

// IndexarReporte genera y guarda embeddings en imagen_mascota para todas las fotos de un reporte.
func (uc *iaUseCase) IndexarReporte(ctx context.Context, reporte *entity.ReporteMascota) error {
	if uc.iaService == nil || !uc.iaService.IsConfigured() || reporte == nil {
		return nil
	}

	for _, img := range reporte.Imagenes {
		imgURL := strings.TrimSpace(img.URL)
		if imgURL == "" || img.IDImagenMascota == "" {
			continue
		}

		res, err := uc.iaService.EmbedURL(ctx, imgURL, "")
		if err != nil {
			log.Printf("[IA] Error generando embedding para imagen %s (reporte %s): %v", img.IDImagenMascota, reporte.IDReporteMascota, err)
			continue
		}

		if err := uc.iaRepo.ActualizarEmbeddingImagen(ctx, img.IDImagenMascota, res.Embedding, res.Model); err != nil {
			log.Printf("[IA] Error guardando embedding en BD para imagen %s: %v", img.IDImagenMascota, err)
			continue
		}

		log.Printf("[IA] Imagen %s indexada (%s, %dd, %dms)", img.IDImagenMascota, res.Model, res.Dimension, res.ElapsedMs)
	}
	return nil
}

func (uc *iaUseCase) ObtenerCuota(ctx context.Context, idUsuario string) (*entity.LimiteComparacionUsuario, error) {
	return uc.iaRepo.ObtenerOCrearLimite(ctx, idUsuario)
}

func (uc *iaUseCase) ListarHistorial(ctx context.Context, idUsuario string, limit int) ([]entity.IntentoComparacion, error) {
	return uc.iaRepo.ListarIntentosUsuario(ctx, idUsuario, limit)
}

func (uc *iaUseCase) IndexarPendientes(ctx context.Context, modeloObjetivo string, limit int) (*IndexarPendientesOutput, error) {
	if uc.iaService == nil || !uc.iaService.IsConfigured() {
		return nil, ErrIANoConfigurada
	}

	imgs, err := uc.iaRepo.ObtenerImagenesSinEmbedding(ctx, modeloObjetivo, limit)
	if err != nil {
		return nil, err
	}

	out := &IndexarPendientesOutput{
		Procesadas: len(imgs),
		Modelo:     modeloObjetivo,
	}

	for _, img := range imgs {
		res, err := uc.iaService.EmbedURL(ctx, img.URL, modeloObjetivo)
		if err != nil {
			out.Fallidas++
			log.Printf("[IA] Batch error imagen %s: %v", img.IDImagenMascota, err)
			continue
		}
		if err := uc.iaRepo.ActualizarEmbeddingImagen(ctx, img.IDImagenMascota, res.Embedding, res.Model); err != nil {
			out.Fallidas++
			log.Printf("[IA] Batch error guardando %s: %v", img.IDImagenMascota, err)
			continue
		}
		out.Exitosas++
		out.Modelo = res.Model
	}

	return out, nil
}

func (uc *iaUseCase) CompararMascota(ctx context.Context, input CompararMascotaInput) (*CompararMascotaOutput, error) {
	if uc.iaService == nil || !uc.iaService.IsConfigured() {
		return nil, ErrIANoConfigurada
	}
	if strings.TrimSpace(input.ImageURL) == "" && len(input.ImageBytes) == 0 {
		return nil, ErrIAImagenRequerida
	}

	// 1. Verificar cuota (admin y moderador tienen bypass de límite)
	esStaff := false
	if u, err := uc.usuarioRepo.GetForAuth(ctx, input.IDUsuario); err == nil && u != nil && u.Role != nil {
		slug := strings.ToLower(u.Role.Slug)
		esStaff = slug == "admin" || slug == "moderator"
	}

	limite, err := uc.iaRepo.ObtenerOCrearLimite(ctx, input.IDUsuario)
	if err != nil {
		return nil, fmt.Errorf("error verificando cuota IA: %w", err)
	}
	if !esStaff && limite.IntentosUsados >= limite.IntentosMaximos {
		return nil, ErrIACuotaAgotada
	}

	// 2. Registrar intento
	imagenRef := strings.TrimSpace(input.ImageURL)
	if imagenRef == "" {
		imagenRef = "upload:" + input.ImageFilename
	}
	intento := &entity.IntentoComparacion{
		IDIntentoComparacion: uuid.New().String(),
		IDUsuario:            input.IDUsuario,
		ImagenSubida:         imagenRef,
		Estado:               "procesando",
		CreadoEn:             time.Now(),
	}
	if err := uc.iaRepo.CrearIntento(ctx, intento); err != nil {
		return nil, fmt.Errorf("error registrando intento IA: %w", err)
	}

	// 3. Etapa 1: obtener embedding desde HuellitasIA
	var embedRes *service.IAEmbedResult
	if len(input.ImageBytes) > 0 {
		embedRes, err = uc.iaService.EmbedBytes(ctx, input.ImageFilename, input.ImageBytes, input.Modelo)
	} else {
		embedRes, err = uc.iaService.EmbedURL(ctx, input.ImageURL, input.Modelo)
	}
	if err != nil {
		_ = uc.iaRepo.ActualizarEstadoIntento(ctx, intento.IDIntentoComparacion, "fallido")
		return nil, err
	}

	// 4. Búsqueda híbrida en Supabase (pgvector + filtros SQL/PostGIS)
	filtros := repository.BusquedaIAFiltros{
		Limite:          input.Limite,
		UmbralSimilitud: input.UmbralSimilitud,
		IDEspecie:       input.IDEspecie,
		Estados:         input.Estados,
		Lat:             input.Lat,
		Lng:             input.Lng,
		RadioKm:         input.RadioKm,
	}
	matches, err := uc.iaRepo.BuscarCoincidencias(ctx, embedRes.Embedding, filtros)
	if err != nil {
		_ = uc.iaRepo.ActualizarEstadoIntento(ctx, intento.IDIntentoComparacion, "fallido")
		return nil, fmt.Errorf("error buscando coincidencias en pgvector: %w", err)
	}

	dtos := make([]CoincidenciaIADTO, 0, len(matches))
	coincidenciasDB := make([]entity.CoincidenciaComparacion, 0, len(matches))

	for _, m := range matches {
		pct := calibrateDINOv2Score(m.Similitud)
		dtos = append(dtos, CoincidenciaIADTO{
			IDReporteMascota: m.IDReporteMascota,
			IDImagenMascota:  m.IDImagenMascota,
			URLImagen:        m.URLImagen,
			NombreMascota:    m.NombreMascota,
			Estado:           m.Estado,
			IDEspecie:        m.IDEspecie,
			Departamento:     m.Departamento,
			Distrito:         m.Distrito,
			DistanciaKm:      m.DistanciaKm,
			Coseno:           math.Round(m.Similitud*10000) / 10000,
			SimilitudPct:     math.Round(pct*10) / 10,
		})
		coincidenciasDB = append(coincidenciasDB, entity.CoincidenciaComparacion{
			IDCoincidencia:              uuid.New().String(),
			IDIntento:                   intento.IDIntentoComparacion,
			IDReporteMascotaCoincidente: m.IDReporteMascota,
			PuntajeSimilitud:            float32(m.Similitud),
			RevisadoPorUsuario:          false,
			CreadoEn:                    time.Now(),
		})
	}

	// 5. Etapa 2 (opcional): Juez Visual VLM sobre el Top 3
	vlmUsado := false
	if input.UsarVLM && len(dtos) > 0 {
		queryImgForVLM := strings.TrimSpace(input.ImageURL)
		if queryImgForVLM == "" && len(input.ImageBytes) > 0 {
			mime := input.ImageMime
			if mime == "" {
				mime = "image/jpeg"
			}
			queryImgForVLM = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(input.ImageBytes)
		}

		topN := 3
		if len(dtos) < topN {
			topN = len(dtos)
		}
		candidates := make([]service.IARerankCandidate, 0, topN)
		for i := 0; i < topN; i++ {
			candidates = append(candidates, service.IARerankCandidate{
				ID:          dtos[i].IDReporteMascota,
				Name:        dtos[i].NombreMascota,
				Image:       dtos[i].URLImagen,
				VectorScore: float32(dtos[i].Coseno),
			})
		}

		if rerankRes, rErr := uc.iaService.RerankTop(ctx, queryImgForVLM, candidates); rErr == nil && rerankRes != nil {
			vlmUsado = true
			byID := make(map[string]service.IARerankItem, len(rerankRes.Results))
			for _, item := range rerankRes.Results {
				byID[item.ID] = item
			}
			for i := range dtos {
				if v, ok := byID[dtos[i].IDReporteMascota]; ok {
					prob := v.Probability
					dtos[i].VLMProbabilidad = &prob
					dtos[i].VLMFaceMatch = v.FaceMatch
					dtos[i].VLMCoatMatch = v.CoatMatch
					dtos[i].VLMVeredicto = v.Verdict
					dtos[i].VLMRazon = v.Reason
				}
			}
		} else if rErr != nil {
			log.Printf("[IA] Aviso: Etapa 2 VLM falló (se devuelven resultados de Etapa 1): %v", rErr)
		}
	}

	// 6. Persistir coincidencias, marcar intento completado y consumir cuota
	_ = uc.iaRepo.GuardarCoincidencias(ctx, coincidenciasDB)
	_ = uc.iaRepo.ActualizarEstadoIntento(ctx, intento.IDIntentoComparacion, "completado")
	_ = uc.iaRepo.IncrementarIntentosUsados(ctx, input.IDUsuario)

	return &CompararMascotaOutput{
		IDIntento:      intento.IDIntentoComparacion,
		Modelo:         embedRes.Model,
		Dimension:      embedRes.Dimension,
		ElapsedMs:      embedRes.ElapsedMs,
		VLMUsado:       vlmUsado,
		IntentosUsados: limite.IntentosUsados + 1,
		IntentosMax:    limite.IntentosMaximos,
		Coincidencias:  dtos,
	}, nil
}

// calibrateDINOv2Score mapea el coseno de DINOv2 FP32 a una escala realista (0-100%).
func calibrateDINOv2Score(cos float64) float64 {
	if cos <= 0.08 {
		return 0
	}
	if cos >= 0.99 {
		return 100
	}
	lerp := func(x, x0, x1, y0, y1 float64) float64 {
		return y0 + ((x-x0)/(x1-x0))*(y1-y0)
	}
	switch {
	case cos < 0.35:
		return lerp(cos, 0.08, 0.35, 0, 35)
	case cos < 0.60:
		return lerp(cos, 0.35, 0.60, 35, 72)
	case cos < 0.85:
		return lerp(cos, 0.60, 0.85, 72, 90)
	default:
		return lerp(cos, 0.85, 0.99, 90, 99)
	}
}
