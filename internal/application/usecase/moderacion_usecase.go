package usecase

import (
	"context"
	"errors"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"time"

	"github.com/google/uuid"
)

type ModeracionUseCase interface {
	EjecutarAccion(ctx context.Context, idModerador string, req EjecutarAccionInput) (*entity.RegistroModeracion, error)
	RevertirAccion(ctx context.Context, idRegistro string, idRevertidor string) error
	GetAll(ctx context.Context, filtros repository.ModeracionFiltros) ([]entity.RegistroModeracion, int64, error)
	GetByID(ctx context.Context, id string) (*entity.RegistroModeracion, error)
	EliminarAccion(ctx context.Context, id string) error
}

type EjecutarAccionInput struct {
	Accion       string
	TipoObjetivo string
	IDObjetivo   string
	Razon        string
	BaneadoHasta    *time.Time
	DiasBaneado     *int
	TipoRestriccion string
}

type moderacionUseCase struct {
	repo         repository.ModeracionRepository
	usuarioRepo  repository.UsuarioRepository
	comentarioRepo repository.ComentarioRepository
	reporteRepo  repository.ReporteMascotaRepository
}

func NewModeracionUseCase(
	repo repository.ModeracionRepository,
	usuarioRepo repository.UsuarioRepository,
	comentarioRepo repository.ComentarioRepository,
	reporteRepo repository.ReporteMascotaRepository,
) ModeracionUseCase {
	return &moderacionUseCase{
		repo:           repo,
		usuarioRepo:    usuarioRepo,
		comentarioRepo: comentarioRepo,
		reporteRepo:    reporteRepo,
	}
}

func (uc *moderacionUseCase) EjecutarAccion(ctx context.Context, idModerador string, req EjecutarAccionInput) (*entity.RegistroModeracion, error) {
	// Validar que la combinación accion/tipo_objetivo sea coherente
	if err := validarAccionObjetivo(req.Accion, req.TipoObjetivo); err != nil {
		return nil, err
	}

	// Ejecutar el efecto real de la acción
	if err := uc.aplicarEfecto(ctx, req.Accion, req.IDObjetivo, req.BaneadoHasta, req.TipoRestriccion, req.Razon, idModerador); err != nil {
		return nil, err
	}

	// Registrar la acción
	id := uuid.New().String()

	registro := &entity.RegistroModeracion{
		IDModeracion:       id,
		IDUsuarioModerador: idModerador,
		Accion:             req.Accion,
		TipoObjetivo:       req.TipoObjetivo,
		IDObjetivo:         req.IDObjetivo,
		Razon:              req.Razon,
		DiasBaneado:        req.DiasBaneado,
		TipoRestriccion:    req.TipoRestriccion,
	}

	if err := uc.repo.Create(ctx, registro); err != nil {
		return nil, err
	}

	// Recargar con relaciones
	reg, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	uc.resolverNombreObjetivo(ctx, reg)
	return reg, nil
}

func (uc *moderacionUseCase) RevertirAccion(ctx context.Context, idRegistro string, idRevertidor string) error {
	registro, err := uc.repo.GetByID(ctx, idRegistro)
	if err != nil {
		return errors.New("registro de moderación no encontrado")
	}
	if registro.Revertido {
		return errors.New("esta acción ya fue revertida")
	}

	// Revertir el efecto real
	if err := uc.revertirEfecto(ctx, registro.Accion, registro.IDObjetivo, registro.TipoRestriccion); err != nil {
		return err
	}

	return uc.repo.Revertir(ctx, idRegistro, idRevertidor)
}

func (uc *moderacionUseCase) GetAll(ctx context.Context, filtros repository.ModeracionFiltros) ([]entity.RegistroModeracion, int64, error) {
	registros, total, err := uc.repo.GetAll(ctx, filtros)
	if err != nil {
		return nil, 0, err
	}
	for i := range registros {
		uc.resolverNombreObjetivo(ctx, &registros[i])
	}
	return registros, total, nil
}

func (uc *moderacionUseCase) GetByID(ctx context.Context, id string) (*entity.RegistroModeracion, error) {
	reg, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	uc.resolverNombreObjetivo(ctx, reg)
	return reg, nil
}

func (uc *moderacionUseCase) EliminarAccion(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *moderacionUseCase) resolverNombreObjetivo(ctx context.Context, r *entity.RegistroModeracion) {
	if r == nil {
		return
	}
	switch r.TipoObjetivo {
	case entity.ObjetivoUsuario:
		u, err := uc.usuarioRepo.GetByID(ctx, r.IDObjetivo)
		if err == nil && u != nil {
			r.NombreObjetivo = u.Nombre
		}
	case entity.ObjetivoReporte:
		rep, err := uc.reporteRepo.FindByID(ctx, r.IDObjetivo)
		if err == nil && rep != nil {
			if rep.Nombre != "" {
				r.NombreObjetivo = rep.Nombre
			} else {
				r.NombreObjetivo = "Mascota sin nombre"
			}
		}
	case entity.ObjetivoComentario:
		c, err := uc.comentarioRepo.FindByID(ctx, r.IDObjetivo)
		if err == nil && c != nil {
			runes := []rune(c.Contenido)
			if len(runes) > 30 {
				r.NombreObjetivo = string(runes[:30]) + "..."
			} else {
				r.NombreObjetivo = c.Contenido
			}
		}
	}
}

// aplicarEfecto ejecuta el cambio real en la entidad objetivo.
func (uc *moderacionUseCase) aplicarEfecto(ctx context.Context, accion, idObjetivo string, hasta *time.Time, tipoRestriccion, razon, idModerador string) error {
	switch accion {
	case entity.AccionBanearUsuario:
		return uc.usuarioRepo.UpdateBaneadoStatus(ctx, idObjetivo, true, hasta)
	case entity.AccionDesbanearUsuario:
		return uc.usuarioRepo.UpdateBaneadoStatus(ctx, idObjetivo, false, nil)
	case entity.AccionEliminarPublicacion:
		return uc.reporteRepo.Delete(ctx, idObjetivo)
	case entity.AccionEliminarComentario:
		// Eliminación lógica: pasamos string vacío como idUsuario para forzar eliminación por moderador
		return uc.comentarioRepo.DeleteByModerador(ctx, idObjetivo)
	case entity.AccionRestringirUsuario:
		if hasta == nil {
			return errors.New("la fecha de fin es requerida para restricciones")
		}
		return uc.usuarioRepo.AddRestriccion(ctx, idObjetivo, entity.Restriccion{
			Tipo:       tipoRestriccion,
			Hasta:      *hasta,
			Razon:      razon,
			CreadoEn:   time.Now(),
			BaneadoPor: idModerador,
		})
	}
	return nil
}

// revertirEfecto deshace el efecto de una acción previa.
func (uc *moderacionUseCase) revertirEfecto(ctx context.Context, accion, idObjetivo, tipoRestriccion string) error {
	switch accion {
	case entity.AccionBanearUsuario:
		// Revertir un baneo = desbanear
		return uc.usuarioRepo.UpdateBaneadoStatus(ctx, idObjetivo, false, nil)
	case entity.AccionDesbanearUsuario:
		// Revertir un desbaneo = volver a banear (sin fecha específica por defecto al revertir desbaneo)
		return uc.usuarioRepo.UpdateBaneadoStatus(ctx, idObjetivo, true, nil)
	case entity.AccionRestringirUsuario:
		return uc.usuarioRepo.RemoveRestriccion(ctx, idObjetivo, tipoRestriccion)
	// Eliminar publicación/comentario no es reversible automáticamente
	case entity.AccionEliminarPublicacion, entity.AccionEliminarComentario:
		return errors.New("no se puede revertir automáticamente la eliminación de contenido")
	}
	return nil
}

func validarAccionObjetivo(accion, tipoObjetivo string) error {
	validos := map[string]string{
		entity.AccionBanearUsuario:       entity.ObjetivoUsuario,
		entity.AccionDesbanearUsuario:    entity.ObjetivoUsuario,
		entity.AccionRestringirUsuario:   entity.ObjetivoUsuario,
		entity.AccionEliminarPublicacion: entity.ObjetivoReporte,
		entity.AccionEliminarComentario:  entity.ObjetivoComentario,
	}
	esperado, ok := validos[accion]
	if !ok {
		return errors.New("acción no reconocida")
	}
	if tipoObjetivo != esperado {
		return errors.New("el tipo_objetivo no corresponde a la acción indicada")
	}
	return nil
}
