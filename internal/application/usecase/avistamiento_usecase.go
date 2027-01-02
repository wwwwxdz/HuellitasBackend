package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
)

var (
	ErrAvistamientoPropio       = errors.New("no puedes reportar un avistamiento en tu propio reporte")
	ErrReporteCerrado           = errors.New("no se pueden reportar avistamientos en un reporte cerrado")
	ErrAvistamientoNoEncontrado = errors.New("avistamiento no encontrado")
	ErrAvistamientoSinPermiso   = errors.New("no tienes permiso para modificar o eliminar este avistamiento")
	ErrAvistamientoEstadoInval  = errors.New("estado de avistamiento inválido")
)

// AvistamientoUseCase define las operaciones de negocio para avistamientos.
type AvistamientoUseCase interface {
	Create(ctx context.Context, idReporte string, idUsuarioInformante string, req *dto.CreateAvistamientoRequest) (*dto.AvistamientoDTO, error)
	GetByReporteID(ctx context.Context, reporteID string) ([]dto.AvistamientoDTO, error)
	UpdateEstado(ctx context.Context, id, idUsuario, rol string, estado int) error
	Delete(ctx context.Context, id, idUsuario, rol string) error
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
		return nil, ErrReporteNoEncontrado
	}

	// 1.1 Validar que el usuario no reporte un avistamiento en su propio reporte
	if strings.EqualFold(strings.TrimSpace(idUsuarioInformante), strings.TrimSpace(reporte.IDUsuario)) {
		return nil, ErrAvistamientoPropio
	}

	// 1.2 Validar que el reporte no esté cerrado (4=reunido, 6=adoptado)
	if reporte.Estado == 4 || reporte.Estado == 6 {
		return nil, ErrReporteCerrado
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
		informante, errUser := uc.usuarioRepo.GetBasicByID(ctx, idUsuarioInformante)
		nombreInformante := "Un usuario"
		if errUser == nil && informante != nil {
			nombreInformante = informante.Nombre
		}

		nombreMascota := "tu mascota"
		if reporte.Nombre != "" {
			nombreMascota = reporte.Nombre
		}

		targetOrgID := ""
		if reporte.IDOrganizacion != nil {
			targetOrgID = *reporte.IDOrganizacion
		}
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:      reporte.IDUsuario,
			IDOrganizacion: targetOrgID,
			IDActor:        idUsuarioInformante,
			Tipo:           entity.NotifTipoAvistamiento,
			Mensaje:        fmt.Sprintf("¡%s reportó un nuevo avistamiento de %s!", nombreInformante, nombreMascota),
			EntidadTipo:    entity.NotifEntidadReporte,
			IDEntidad:      idReporte,
		})
	}

	// 5. Notificar a usuarios cercanos al avistamiento en segundo plano
	go uc.notificarUsuariosCercanos(idReporte, idUsuarioInformante, avistamiento.Latitud, avistamiento.Longitud)

	// 6. Mapear a DTO
	userDTO := uc.toUsuarioResumenDTO(ctx, idUsuarioInformante, entity.Usuario{})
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
	informante, err := uc.usuarioRepo.GetBasicByID(ctx, idInformante)
	if err != nil {
		return
	}

	// 3. Buscar usuarios interesados cercanos filtrando por preferencias (estado=3 avistamiento y especie del reporte)
	estadoAvistamiento := 3
	usuarios, err := uc.usuarioRepo.FindUsersByAreaOfInterest(ctx, lat, lng, idInformante, &estadoAvistamiento, reporte.IDEspecie)
	if err != nil {
		fmt.Printf("ERROR: falló búsqueda de usuarios cercanos para avistamiento: %v\n", err)
		return
	}

	nombreMascota := "una mascota"
	if reporte.Nombre != "" {
		nombreMascota = reporte.Nombre
	}
	mensaje := fmt.Sprintf("¡%s reportó un avistamiento de %s cerca de tu zona! 🐾", informante.Nombre, nombreMascota)

	// 4. Notificar en lote (1 batch SQL + 1 multicast FCM en bloques de 500)
	destinatarios := make([]DestinatarioNotificacion, 0, len(usuarios))
	for _, u := range usuarios {
		// SEGURIDAD: Evitar notificar al informante o al creador del reporte (que ya recibe la suya directa)
		if u.IDUsuario == idInformante || u.IDUsuario == reporte.IDUsuario {
			continue
		}
		destinatarios = append(destinatarios, DestinatarioNotificacion{
			IDUsuario: u.IDUsuario,
			FCMToken:  u.FCMToken,
		})
	}
	if len(destinatarios) == 0 {
		return
	}

	_ = uc.notifUC.CrearNotificacionesEnLote(ctx, CrearNotificacionesLoteInput{
		Destinatarios: destinatarios,
		IDActor:       idInformante,
		Tipo:          entity.NotifTipoAvistamientoCercano,
		Mensaje:       mensaje,
		EntidadTipo:   entity.NotifEntidadReporte,
		IDEntidad:     idReporte,
	})
}

func (uc *avistamientoUseCase) GetByReporteID(ctx context.Context, reporteID string) ([]dto.AvistamientoDTO, error) {
	list, err := uc.avistamientoRepo.GetByReporteID(ctx, reporteID)
	if err != nil {
		return nil, err
	}

	dtos := make([]dto.AvistamientoDTO, len(list))
	for i, item := range list {
		userDTO := uc.toUsuarioResumenDTO(ctx, item.IDUsuarioInformante, item.UsuarioInformante)
		dtos[i] = *uc.toDTO(&item, userDTO)
	}

	return dtos, nil
}

func isStaffRol(rol string) bool {
	r := strings.ToLower(strings.TrimSpace(rol))
	return r == "admin" || r == "moderator" || r == "moderador"
}

func (uc *avistamientoUseCase) UpdateEstado(ctx context.Context, id, idUsuario, rol string, estado int) error {
	if estado < 1 || estado > 3 {
		return ErrAvistamientoEstadoInval
	}

	avistamiento, err := uc.avistamientoRepo.GetByID(ctx, id)
	if err != nil || avistamiento == nil {
		return ErrAvistamientoNoEncontrado
	}

	if !isStaffRol(rol) {
		reporte, err := uc.reporteRepo.FindBasicByID(ctx, avistamiento.IDReporteMascota)
		if err != nil || reporte == nil {
			return ErrReporteNoEncontrado
		}
		if !strings.EqualFold(strings.TrimSpace(reporte.IDUsuario), strings.TrimSpace(idUsuario)) {
			return ErrAvistamientoSinPermiso
		}
	}

	return uc.avistamientoRepo.UpdateEstado(ctx, id, estado)
}

func (uc *avistamientoUseCase) Delete(ctx context.Context, id, idUsuario, rol string) error {
	avistamiento, err := uc.avistamientoRepo.GetByID(ctx, id)
	if err != nil || avistamiento == nil {
		return ErrAvistamientoNoEncontrado
	}

	if !isStaffRol(rol) {
		esInformante := strings.EqualFold(strings.TrimSpace(avistamiento.IDUsuarioInformante), strings.TrimSpace(idUsuario))
		esDuenoReporte := false
		if !esInformante {
			if reporte, err := uc.reporteRepo.FindBasicByID(ctx, avistamiento.IDReporteMascota); err == nil && reporte != nil {
				esDuenoReporte = strings.EqualFold(strings.TrimSpace(reporte.IDUsuario), strings.TrimSpace(idUsuario))
			}
		}
		if !esInformante && !esDuenoReporte {
			return ErrAvistamientoSinPermiso
		}
	}

	return uc.avistamientoRepo.Delete(ctx, id)
}

// Usa el usuario preloaded (evita N+1 SQL) y solo consulta BD si faltara.
func (uc *avistamientoUseCase) toUsuarioResumenDTO(ctx context.Context, idUsuario string, preloaded entity.Usuario) *dto.UsuarioResumenDTO {
	if preloaded.IDUsuario != "" {
		res := dto.ToUsuarioResumenDTO(preloaded)
		return &res
	}
	u, err := uc.usuarioRepo.GetBasicByID(ctx, idUsuario)
	if err != nil || u == nil {
		return nil
	}
	res := dto.ToUsuarioResumenDTO(*u)
	return &res
}

func (uc *avistamientoUseCase) toDTO(a *entity.Avistamiento, userDTO *dto.UsuarioResumenDTO) *dto.AvistamientoDTO {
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
