package usecase

import (
	"context"
	"errors"
	"fmt"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)


type DenunciaUseCase interface {
	Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error)
	GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error)
	GetByID(ctx context.Context, id string) (*entity.Denuncia, error)
	UpdateEstado(ctx context.Context, id string, idModerador string, estado string) error
}

type CrearDenunciaInput struct {
	TipoObjetivo string
	IDObjetivo   string
	Motivo       string
	Descripcion  string
}

type denunciaUseCase struct {
	repo           repository.DenunciaRepository
	usuarioRepo    repository.UsuarioRepository
	reporteRepo    repository.ReporteMascotaRepository
	comentarioRepo repository.ComentarioRepository
	chatRepo       repository.ChatRepository
	notifUC        NotificacionUseCase
	moderacionRepo repository.ModeracionRepository
}

func NewDenunciaUseCase(
	repo repository.DenunciaRepository,
	usuarioRepo repository.UsuarioRepository,
	reporteRepo repository.ReporteMascotaRepository,
	comentarioRepo repository.ComentarioRepository,
	chatRepo repository.ChatRepository,
	notifUC NotificacionUseCase,
	moderacionRepo repository.ModeracionRepository,
) DenunciaUseCase {
	return &denunciaUseCase{
		repo:           repo,
		usuarioRepo:    usuarioRepo,
		reporteRepo:    reporteRepo,
		comentarioRepo: comentarioRepo,
		chatRepo:       chatRepo,
		notifUC:        notifUC,
		moderacionRepo: moderacionRepo,
	}
}

func (uc *denunciaUseCase) Crear(ctx context.Context, idDenunciante string, req CrearDenunciaInput) (*entity.Denuncia, error) {
	// Evitar denuncias duplicadas del mismo usuario sobre el mismo objetivo
	existe, err := uc.repo.ExisteDenuncia(ctx, idDenunciante, req.TipoObjetivo, req.IDObjetivo)
	if err != nil {
		return nil, err
	}
	if existe {
		return nil, errors.New("ya has denunciado este contenido anteriormente")
	}

	// La DB genera el IDDenuncia automáticamente con gen_random_uuid()
	denuncia := &entity.Denuncia{
		IDDenunciante: idDenunciante,
		TipoObjetivo:  req.TipoObjetivo,
		IDObjetivo:    req.IDObjetivo,
		Motivo:        req.Motivo,
		Descripcion:   req.Descripcion,
		Estado:        entity.DenunciaPendiente,
	}

	if err := uc.repo.Create(ctx, denuncia); err != nil {
		return nil, err
	}

	// Recargar con relaciones usando el ID asignado por la DB
	return uc.repo.GetByID(ctx, denuncia.IDDenuncia)
}

func (uc *denunciaUseCase) GetAll(ctx context.Context, filtros repository.DenunciaFiltros) ([]entity.Denuncia, int64, error) {
	denuncias, total, err := uc.repo.GetAll(ctx, filtros)
	if err != nil {
		return nil, 0, err
	}

	for i := range denuncias {
		uc.enriquecerDenuncia(ctx, &denuncias[i])
	}

	return denuncias, total, nil
}

func (uc *denunciaUseCase) GetByID(ctx context.Context, id string) (*entity.Denuncia, error) {
	denuncia, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	uc.enriquecerDenuncia(ctx, denuncia)
	return denuncia, nil
}

func (uc *denunciaUseCase) UpdateEstado(ctx context.Context, id string, idModerador string, estado string) error {
	d, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("denuncia no encontrada")
	}
	
	if err := uc.repo.UpdateEstado(ctx, id, estado); err != nil {
		return err
	}

	// Registrar en auditoría cuando se marca como revisada o descartada (castigada ya se registra vía moderación)
	if uc.moderacionRepo != nil && idModerador != "" && (estado == entity.DenunciaRevisada || estado == entity.DenunciaDescartada) {
		accion := entity.AccionRevisarDenuncia
		if estado == entity.DenunciaDescartada {
			accion = entity.AccionDescartarDenuncia
		}
		tipoObj := d.TipoObjetivo
		if tipoObj == entity.DenunciaObjetivoPerfil {
			tipoObj = entity.ObjetivoUsuario
		}
		_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
			IDModeracion:       uuid.New().String(),
			IDUsuarioModerador: idModerador,
			Accion:             accion,
			TipoObjetivo:       tipoObj,
			IDObjetivo:         d.IDObjetivo,
			Razon:              fmt.Sprintf("Denuncia %s (%s)", estado, d.Motivo),
		})
	}

	// Si se marca como revisada, notificar al denunciante
	if estado == entity.DenunciaRevisada {
		uc.enriquecerDenuncia(ctx, d)
		nombreDenunciado := d.ObjetivoUsuarioNombre
		if nombreDenunciado == "" {
			nombreDenunciado = "el usuario reportado"
		}
		
		mensaje := fmt.Sprintf("Tu reporte hacia %s ha sido revisado por nuestro equipo de moderación.", nombreDenunciado)
		
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   d.IDDenunciante,
			IDActor:     "",
			Tipo:        entity.NotifTipoModeracion,
			Mensaje:     mensaje,
			EntidadTipo: entity.NotifEntidadDenuncia,
			IDEntidad:   d.IDDenuncia,
		})
	}

	return nil
}

func (uc *denunciaUseCase) enriquecerDenuncia(ctx context.Context, d *entity.Denuncia) {
	switch d.TipoObjetivo {
	case entity.DenunciaObjetivoPerfil:
		u, err := uc.usuarioRepo.GetByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = u.Nombre
			d.ObjetivoImagen = u.FotoPerfil
			d.ObjetivoUsuarioID = u.IDUsuario
			d.ObjetivoUsuarioNombre = u.Nombre
		}
	case entity.DenunciaObjetivoReporte:
		r, err := uc.reporteRepo.FindByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = r.Nombre
			if len(r.Imagenes) > 0 {
				d.ObjetivoImagen = r.Imagenes[0].URL
			}
			d.ObjetivoUsuarioID = r.IDUsuario
			d.ObjetivoUsuarioNombre = r.Usuario.Nombre
			if d.ObjetivoUsuarioNombre == "" {
				u, err := uc.usuarioRepo.GetByID(ctx, r.IDUsuario)
				if err == nil {
					d.ObjetivoUsuarioNombre = u.Nombre
				}
			}
		} else {
			// Si d.IDObjetivo no es un reporte, podría ser el ID del creador del reporte directamente
			u, errU := uc.usuarioRepo.GetByID(ctx, d.IDObjetivo)
			if errU == nil {
				d.ObjetivoUsuarioID = u.IDUsuario
				d.ObjetivoUsuarioNombre = u.Nombre
				d.ObjetivoNombre = "Reporte de " + u.Nombre
				d.ObjetivoImagen = u.FotoPerfil
			}
		}
	case entity.DenunciaObjetivoComentario:
		c, err := uc.comentarioRepo.FindByID(ctx, d.IDObjetivo)
		if err == nil {
			d.ObjetivoNombre = "Comentario de " + c.Usuario.Nombre
			d.ObjetivoImagen = c.Usuario.FotoPerfil
			d.ObjetivoUsuarioID = c.IDUsuario
			d.ObjetivoUsuarioNombre = c.Usuario.Nombre
			if d.ObjetivoUsuarioNombre == "" {
				u, err := uc.usuarioRepo.GetByID(ctx, c.IDUsuario)
				if err == nil {
					d.ObjetivoUsuarioNombre = u.Nombre
				}
			}
		}
	case entity.DenunciaObjetivoChat:
		chat, err := uc.chatRepo.GetByID(ctx, d.IDObjetivo)
		if err == nil && chat != nil {
			idDenunciado := chat.IDUsuarioUno
			if chat.IDUsuarioUno == d.IDDenunciante {
				idDenunciado = chat.IDUsuarioDos
			}
			u, errU := uc.usuarioRepo.GetByID(ctx, idDenunciado)
			if errU == nil && u != nil {
				d.ObjetivoNombre = "Chat con " + u.Nombre
				d.ObjetivoImagen = u.FotoPerfil
				d.ObjetivoUsuarioID = u.IDUsuario
				d.ObjetivoUsuarioNombre = u.Nombre
			}
		}
	}
}
