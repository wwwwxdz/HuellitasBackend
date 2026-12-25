package usecase

import (
	"context"
	"errors"
	"strings"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"gorm.io/gorm"
)

var (
	ErrColeccionNoEncontrada      = errors.New("colección no encontrada")
	ErrColeccionNoAutorizada      = errors.New("no tienes permiso para acceder a esta colección")
	ErrColeccionNombreDuplicado   = errors.New("ya tienes una colección con ese nombre")
	ErrColeccionNombreInvalido    = errors.New("el nombre de la colección es obligatorio")
	ErrReporteNoEncontrado        = errors.New("reporte no encontrado")
	ErrGuardadoNoEncontrado       = errors.New("el reporte no está en tus guardados")
)

type ColeccionUseCase interface {
	// Colecciones
	CrearColeccion(ctx context.Context, idUsuario string, req dto.CreateColeccionRequest) (*dto.ColeccionDTO, error)
	ListarMisColecciones(ctx context.Context, idUsuario string) ([]dto.ColeccionDTO, error)
	ListarColeccionesUsuario(ctx context.Context, idUsuarioSolicitante, idUsuarioObjetivo string) ([]dto.ColeccionDTO, error)
	ObtenerColeccion(ctx context.Context, idUsuarioSolicitante, idColeccion string) (*dto.ColeccionDTO, error)
	ActualizarColeccion(ctx context.Context, idUsuario, idColeccion string, req dto.UpdateColeccionRequest) (*dto.ColeccionDTO, error)
	EliminarColeccion(ctx context.Context, idUsuario, idColeccion string) error

	// Guardados
	GuardarReporte(ctx context.Context, idUsuario, idReporte string, idColeccion *string) (*dto.EstadoGuardadoDTO, error)
	QuitarGuardado(ctx context.Context, idUsuario, idReporte string) error
	MoverGuardado(ctx context.Context, idUsuario, idReporte string, idColeccion *string) (*dto.EstadoGuardadoDTO, error)
	EstadoGuardado(ctx context.Context, idUsuario, idReporte string) (*dto.EstadoGuardadoDTO, error)
	ListarGuardados(ctx context.Context, idUsuario string, idColeccion *string, soloSinColeccion bool, page, limit int) ([]dto.GuardadoReporteDTO, int64, error)
	ListarGuardadosColeccion(ctx context.Context, idUsuarioSolicitante, idColeccion string, page, limit int) ([]dto.GuardadoReporteDTO, int64, error)
}

type coleccionUseCase struct {
	coleccionRepo repository.ColeccionRepository
	guardadoRepo  repository.GuardadoReporteRepository
	reporteRepo   repository.ReporteMascotaRepository
}

func NewColeccionUseCase(
	coleccionRepo repository.ColeccionRepository,
	guardadoRepo repository.GuardadoReporteRepository,
	reporteRepo repository.ReporteMascotaRepository,
) ColeccionUseCase {
	return &coleccionUseCase{
		coleccionRepo: coleccionRepo,
		guardadoRepo:  guardadoRepo,
		reporteRepo:   reporteRepo,
	}
}

func (uc *coleccionUseCase) CrearColeccion(ctx context.Context, idUsuario string, req dto.CreateColeccionRequest) (*dto.ColeccionDTO, error) {
	nombre := strings.TrimSpace(req.Nombre)
	if nombre == "" {
		return nil, ErrColeccionNombreInvalido
	}

	existe, err := uc.coleccionRepo.ExistsByUsuarioAndNombre(ctx, idUsuario, nombre, "")
	if err != nil {
		return nil, err
	}
	if existe {
		return nil, ErrColeccionNombreDuplicado
	}

	esPrivada := true
	if req.EsPrivada != nil {
		esPrivada = *req.EsPrivada
	}

	var desc *string
	if req.Descripcion != nil {
		trimmed := strings.TrimSpace(*req.Descripcion)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	coleccion := &entity.Coleccion{
		IDUsuario:   idUsuario,
		Nombre:      nombre,
		Descripcion: desc,
		EsPrivada:   esPrivada,
	}

	if err := uc.coleccionRepo.Create(ctx, coleccion); err != nil {
		return nil, err
	}

	res := dto.ToColeccionDTO(*coleccion)
	return &res, nil
}

func (uc *coleccionUseCase) ListarMisColecciones(ctx context.Context, idUsuario string) ([]dto.ColeccionDTO, error) {
	colecciones, err := uc.coleccionRepo.ListByUsuario(ctx, idUsuario, true)
	if err != nil {
		return nil, err
	}
	return dto.ToColeccionDTOList(colecciones), nil
}

func (uc *coleccionUseCase) ListarColeccionesUsuario(ctx context.Context, idUsuarioSolicitante, idUsuarioObjetivo string) ([]dto.ColeccionDTO, error) {
	incluirPrivadas := idUsuarioSolicitante != "" && idUsuarioSolicitante == idUsuarioObjetivo
	colecciones, err := uc.coleccionRepo.ListByUsuario(ctx, idUsuarioObjetivo, incluirPrivadas)
	if err != nil {
		return nil, err
	}
	return dto.ToColeccionDTOList(colecciones), nil
}

func (uc *coleccionUseCase) ObtenerColeccion(ctx context.Context, idUsuarioSolicitante, idColeccion string) (*dto.ColeccionDTO, error) {
	c, err := uc.coleccionRepo.GetByID(ctx, idColeccion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrColeccionNoEncontrada
		}
		return nil, err
	}

	if c.EsPrivada && c.IDUsuario != idUsuarioSolicitante {
		return nil, ErrColeccionNoAutorizada
	}

	res := dto.ToColeccionDTO(*c)
	return &res, nil
}

func (uc *coleccionUseCase) ActualizarColeccion(ctx context.Context, idUsuario, idColeccion string, req dto.UpdateColeccionRequest) (*dto.ColeccionDTO, error) {
	c, err := uc.coleccionRepo.GetByID(ctx, idColeccion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrColeccionNoEncontrada
		}
		return nil, err
	}
	if c.IDUsuario != idUsuario {
		return nil, ErrColeccionNoAutorizada
	}

	if req.Nombre != nil {
		nombre := strings.TrimSpace(*req.Nombre)
		if nombre == "" {
			return nil, ErrColeccionNombreInvalido
		}
		existe, err := uc.coleccionRepo.ExistsByUsuarioAndNombre(ctx, idUsuario, nombre, idColeccion)
		if err != nil {
			return nil, err
		}
		if existe {
			return nil, ErrColeccionNombreDuplicado
		}
		c.Nombre = nombre
	}

	if req.Descripcion != nil {
		trimmed := strings.TrimSpace(*req.Descripcion)
		if trimmed == "" {
			c.Descripcion = nil
		} else {
			c.Descripcion = &trimmed
		}
	}

	if req.EsPrivada != nil {
		c.EsPrivada = *req.EsPrivada
	}

	if err := uc.coleccionRepo.Update(ctx, c); err != nil {
		return nil, err
	}

	res := dto.ToColeccionDTO(*c)
	return &res, nil
}

func (uc *coleccionUseCase) EliminarColeccion(ctx context.Context, idUsuario, idColeccion string) error {
	c, err := uc.coleccionRepo.GetByID(ctx, idColeccion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrColeccionNoEncontrada
		}
		return err
	}
	if c.IDUsuario != idUsuario {
		return ErrColeccionNoAutorizada
	}
	return uc.coleccionRepo.Delete(ctx, idColeccion, idUsuario)
}

func (uc *coleccionUseCase) validarColeccionPropia(ctx context.Context, idUsuario string, idColeccion *string) (*string, error) {
	if idColeccion == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*idColeccion)
	if trimmed == "" {
		return nil, nil
	}

	c, err := uc.coleccionRepo.GetByID(ctx, trimmed)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrColeccionNoEncontrada
		}
		return nil, err
	}
	if c.IDUsuario != idUsuario {
		return nil, ErrColeccionNoAutorizada
	}
	return &trimmed, nil
}

func (uc *coleccionUseCase) GuardarReporte(ctx context.Context, idUsuario, idReporte string, idColeccion *string) (*dto.EstadoGuardadoDTO, error) {
	if _, err := uc.reporteRepo.FindByID(ctx, idReporte); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReporteNoEncontrado
		}
		return nil, err
	}

	colID, err := uc.validarColeccionPropia(ctx, idUsuario, idColeccion)
	if err != nil {
		return nil, err
	}

	guardado := &entity.GuardadoReporte{
		IDUsuario:        idUsuario,
		IDReporteMascota: idReporte,
		IDColeccion:      colID,
	}
	if err := uc.guardadoRepo.Upsert(ctx, guardado); err != nil {
		return nil, err
	}

	return &dto.EstadoGuardadoDTO{
		Guardado:    true,
		IDColeccion: colID,
	}, nil
}

func (uc *coleccionUseCase) QuitarGuardado(ctx context.Context, idUsuario, idReporte string) error {
	err := uc.guardadoRepo.Delete(ctx, idUsuario, idReporte)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrGuardadoNoEncontrado
	}
	return err
}

func (uc *coleccionUseCase) MoverGuardado(ctx context.Context, idUsuario, idReporte string, idColeccion *string) (*dto.EstadoGuardadoDTO, error) {
	colID, err := uc.validarColeccionPropia(ctx, idUsuario, idColeccion)
	if err != nil {
		return nil, err
	}

	err = uc.guardadoRepo.UpdateColeccion(ctx, idUsuario, idReporte, colID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGuardadoNoEncontrado
		}
		return nil, err
	}

	return &dto.EstadoGuardadoDTO{
		Guardado:    true,
		IDColeccion: colID,
	}, nil
}

func (uc *coleccionUseCase) EstadoGuardado(ctx context.Context, idUsuario, idReporte string) (*dto.EstadoGuardadoDTO, error) {
	if idUsuario == "" {
		return &dto.EstadoGuardadoDTO{Guardado: false}, nil
	}
	g, err := uc.guardadoRepo.GetByUsuarioAndReporte(ctx, idUsuario, idReporte)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.EstadoGuardadoDTO{Guardado: false}, nil
		}
		return nil, err
	}
	return &dto.EstadoGuardadoDTO{
		Guardado:    true,
		IDColeccion: g.IDColeccion,
	}, nil
}

func (uc *coleccionUseCase) ListarGuardados(ctx context.Context, idUsuario string, idColeccion *string, soloSinColeccion bool, page, limit int) ([]dto.GuardadoReporteDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	if idColeccion != nil && *idColeccion != "" {
		if _, err := uc.validarColeccionPropia(ctx, idUsuario, idColeccion); err != nil {
			return nil, 0, err
		}
	}

	guardados, total, err := uc.guardadoRepo.ListByUsuario(ctx, idUsuario, idUsuario, idColeccion, soloSinColeccion, page, limit)
	if err != nil {
		return nil, 0, err
	}

	return dto.ToGuardadoReporteDTOList(guardados), total, nil
}

// ListarGuardadosColeccion permite listar los reportes de una colección propia o pública de otro usuario.
func (uc *coleccionUseCase) ListarGuardadosColeccion(ctx context.Context, idUsuarioSolicitante, idColeccion string, page, limit int) ([]dto.GuardadoReporteDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	c, err := uc.coleccionRepo.GetByID(ctx, idColeccion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, ErrColeccionNoEncontrada
		}
		return nil, 0, err
	}

	if c.EsPrivada && c.IDUsuario != idUsuarioSolicitante {
		return nil, 0, ErrColeccionNoAutorizada
	}

	guardados, total, err := uc.guardadoRepo.ListByUsuario(ctx, c.IDUsuario, idUsuarioSolicitante, &c.IDColeccion, false, page, limit)
	if err != nil {
		return nil, 0, err
	}

	return dto.ToGuardadoReporteDTOList(guardados), total, nil
}
