package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

// AvistamientoUseCase define las operaciones de negocio para avistamientos.
type AvistamientoUseCase interface {
	Create(ctx context.Context, idReporte string, idUsuarioInformante string, req *dto.CreateAvistamientoRequest) (*dto.AvistamientoDTO, error)
	GetByReporteID(ctx context.Context, reporteID string) ([]dto.AvistamientoDTO, error)
	UpdateEstado(ctx context.Context, id string, estado int) error
	Delete(ctx context.Context, id string) error
}

type avistamientoUseCase struct {
	avistamientoRepo repository.AvistamientoRepository
	reporteRepo      repository.ReporteMascotaRepository
	chatRepo         repository.ChatRepository
	usuarioRepo      repository.UsuarioRepository
	notifUC          NotificacionUseCase
}

// NewAvistamientoUseCase crea una nueva instancia del caso de uso de avistamientos.
func NewAvistamientoUseCase(
	avistamientoRepo repository.AvistamientoRepository,
	reporteRepo repository.ReporteMascotaRepository,
	chatRepo repository.ChatRepository,
	usuarioRepo repository.UsuarioRepository,
	notifUC NotificacionUseCase,
) AvistamientoUseCase {
	return &avistamientoUseCase{
		avistamientoRepo: avistamientoRepo,
		reporteRepo:      reporteRepo,
		chatRepo:         chatRepo,
		usuarioRepo:      usuarioRepo,
		notifUC:          notifUC,
	}
}

func (uc *avistamientoUseCase) Create(ctx context.Context, idReporte string, idUsuarioInformante string, req *dto.CreateAvistamientoRequest) (*dto.AvistamientoDTO, error) {
	// 1. Validar que exista el reporte
	reporte, err := uc.reporteRepo.FindByID(ctx, idReporte)
	if err != nil || reporte == nil {
		return nil, errors.New("reporte de mascota no encontrado")
	}

	// 2. Crear la entidad Avistamiento
	avistamiento := &entity.Avistamiento{
		IDReporteMascota:    idReporte,
		IDUsuarioInformante: idUsuarioInformante,
		Latitud:             req.Latitud,
		Longitud:            req.Longitud,
		Radio:               req.Radio,
		FechaAvistamiento:   req.FechaAvistamiento,
		HoraAvistamiento:    req.HoraAvistamiento,
		Ubicacion:           req.Ubicacion,
		Descripcion:         req.Descripcion,
		Estado:              2, // 2=pendiente
	}

	if err := uc.avistamientoRepo.Create(ctx, avistamiento); err != nil {
		return nil, err
	}

	// 3. Crear imágenes del avistamiento
	for _, url := range req.Imagenes {
		img := &entity.ImagenAvistamiento{
			IDAvistamiento: avistamiento.IDAvistamiento,
			URL:            url,
		}
		if err := uc.avistamientoRepo.CreateImagen(ctx, img); err != nil {
			return nil, err
		}
		avistamiento.Imagenes = append(avistamiento.Imagenes, *img)
	}

	// 4. Crear/Obtener chat privado y enviar mensaje de propuesta de avistamiento
	if idUsuarioInformante != reporte.IDUsuario {
		chat, err := uc.chatRepo.CrearOObtener(ctx, idUsuarioInformante, reporte.IDUsuario)
		if err == nil && chat != nil {
			m := &entity.Mensaje{
				IDChat:           chat.IDChat,
				IDRemitente:      idUsuarioInformante,
				Contenido:        avistamiento.IDAvistamiento, // Guardamos el ID del avistamiento
				Tipo:             entity.TipoMensajeAvistamiento,
				IDReporteMascota: &idReporte,
				Leido:            false,
			}
			_ = uc.chatRepo.CrearMensaje(ctx, m)
			_ = uc.chatRepo.MostrarChat(ctx, chat.IDChat)
		}

		// Enviar notificación al dueño del reporte
		informante, errUser := uc.usuarioRepo.GetByID(ctx, idUsuarioInformante)
		nombreInformante := "Un usuario"
		if errUser == nil && informante != nil {
			nombreInformante = informante.Nombre
		}

		nombreMascota := "tu mascota"
		if reporte.Nombre != "" {
			nombreMascota = reporte.Nombre
		}

		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   reporte.IDUsuario,
			IDActor:     idUsuarioInformante,
			Tipo:        "AVISTAMIENTO",
			Mensaje:     fmt.Sprintf("¡%s reportó un nuevo avistamiento de %s!", nombreInformante, nombreMascota),
			EntidadTipo: "REPORTE",
			IDEntidad:   idReporte,
		})
	}

	// 5. Notificar a usuarios cercanos al avistamiento en segundo plano
	go uc.notificarUsuariosCercanos(idReporte, idUsuarioInformante, avistamiento.Latitud, avistamiento.Longitud)

	// 6. Mapear a DTO
	userDTO := uc.toUsuarioPublicoDTO(ctx, idUsuarioInformante)
	return uc.toDTO(avistamiento, userDTO), nil
}

func (uc *avistamientoUseCase) notificarUsuariosCercanos(idReporte string, idInformante string, lat, lng float64) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Obtener el reporte
	reporte, err := uc.reporteRepo.FindByID(ctx, idReporte)
	if err != nil || reporte == nil {
		return
	}

	// 2. Obtener datos del informante
	informante, err := uc.usuarioRepo.GetByID(ctx, idInformante)
	if err != nil {
		return
	}

	// 3. Buscar usuarios interesados cercanos (El SP filtra al informante)
	usuarios, err := uc.usuarioRepo.FindUsersByAreaOfInterest(ctx, lat, lng, idInformante)
	if err != nil {
		fmt.Printf("ERROR: falló búsqueda de usuarios cercanos para avistamiento: %v\n", err)
		return
	}

	nombreMascota := "una mascota"
	if reporte.Nombre != "" {
		nombreMascota = reporte.Nombre
	}
	mensaje := fmt.Sprintf("¡%s reportó un avistamiento de %s cerca de tu zona! 🐾", informante.Nombre, nombreMascota)

	// 4. Notificar a cada uno
	for _, u := range usuarios {
		// SEGURIDAD: Evitar notificar al informante o al creador del reporte (que ya recibe la suya directa)
		if u.IDUsuario == idInformante || u.IDUsuario == reporte.IDUsuario {
			continue
		}

		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   u.IDUsuario,
			IDActor:     idInformante,
			Tipo:        "AVISTAMIENTO_CERCANO",
			Mensaje:     mensaje,
			EntidadTipo: "REPORTE",
			IDEntidad:   idReporte,
		})
	}
}

func (uc *avistamientoUseCase) GetByReporteID(ctx context.Context, reporteID string) ([]dto.AvistamientoDTO, error) {
	list, err := uc.avistamientoRepo.GetByReporteID(ctx, reporteID)
	if err != nil {
		return nil, err
	}

	dtos := make([]dto.AvistamientoDTO, len(list))
	for i, item := range list {
		userDTO := uc.toUsuarioPublicoDTO(ctx, item.IDUsuarioInformante)
		dtos[i] = *uc.toDTO(&item, userDTO)
	}

	return dtos, nil
}

func (uc *avistamientoUseCase) UpdateEstado(ctx context.Context, id string, estado int) error {
	avistamiento, err := uc.avistamientoRepo.GetByID(ctx, id)
	if err != nil || avistamiento == nil {
		return errors.New("avistamiento no encontrado")
	}

	return uc.avistamientoRepo.UpdateEstado(ctx, id, estado)
}

func (uc *avistamientoUseCase) Delete(ctx context.Context, id string) error {
	avistamiento, err := uc.avistamientoRepo.GetByID(ctx, id)
	if err != nil || avistamiento == nil {
		return errors.New("avistamiento no encontrado")
	}

	return uc.avistamientoRepo.Delete(ctx, id)
}

// Helpers de mapeo internos para evitar dependencias
func (uc *avistamientoUseCase) toUsuarioPublicoDTO(ctx context.Context, idUsuario string) *dto.UsuarioPublicoDTO {
	u, err := uc.usuarioRepo.GetByID(ctx, idUsuario)
	if err != nil || u == nil {
		return nil
	}
	return &dto.UsuarioPublicoDTO{
		IDUsuario:    u.IDUsuario,
		Nombre:       u.Nombre,
		Email:        u.Email,
		Telefono:     u.Telefono,
		Departamento: u.Departamento,
		Ciudad:       u.Ciudad,
		Provincia:    u.Provincia,
		Distrito:     u.Distrito,
		FotoPerfil:   u.FotoPerfil,
		Bio:          u.Bio,
	}
}

func (uc *avistamientoUseCase) toDTO(a *entity.Avistamiento, userDTO *dto.UsuarioPublicoDTO) *dto.AvistamientoDTO {
	imgsDTO := make([]dto.ImagenAvistamientoDTO, len(a.Imagenes))
	for i, img := range a.Imagenes {
		imgsDTO[i] = dto.ImagenAvistamientoDTO{
			IDImagenAvistamiento: img.IDImagenAvistamiento,
			URL:                  img.URL,
			CreadoEn:             img.CreadoEn,
		}
	}

	return &dto.AvistamientoDTO{
		IDAvistamiento:      a.IDAvistamiento,
		IDReporteMascota:    a.IDReporteMascota,
		IDUsuarioInformante: a.IDUsuarioInformante,
		Latitud:             a.Latitud,
		Longitud:            a.Longitud,
		Radio:               a.Radio,
		FechaAvistamiento:   a.FechaAvistamiento,
		HoraAvistamiento:    a.HoraAvistamiento,
		Ubicacion:           a.Ubicacion,
		Descripcion:         a.Descripcion,
		Estado:              a.Estado,
		CreadoEn:            a.CreadoEn,
		ActualizadoEn:       a.ActualizadoEn,
		UsuarioInformante:   userDTO,
		Imagenes:            imgsDTO,
	}
}
