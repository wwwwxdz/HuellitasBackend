package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrEventoDatosInvalidos = errors.New("datos del evento inválidos")
	ErrEventoNoEncontrado   = errors.New("evento no encontrado")
	ErrEventoNoAutorizado   = errors.New("no tienes permiso para gestionar eventos en esta organización")
	ErrEventoOrgNoAprobada  = errors.New("la organización debe estar aprobada para publicar eventos")
)

type EventoUseCase interface {
	CrearEvento(ctx context.Context, idOrganizacion, idUsuario string, req dto.CreateEventoOrganizacionRequest) (*dto.EventoOrganizacionDTO, error)
	ListarEventos(ctx context.Context, filter repository.EventoFilter, idSolicitante string) (*dto.EventosPaginatedDTO, error)
	ObtenerPorID(ctx context.Context, idEvento, idSolicitante string) (*dto.EventoOrganizacionDTO, error)
	ActualizarEvento(ctx context.Context, idEvento, idUsuario string, req dto.UpdateEventoOrganizacionRequest) (*dto.EventoOrganizacionDTO, error)
	EliminarEvento(ctx context.Context, idEvento, idUsuario string) error
	ObtenerHistorial(ctx context.Context, idEvento, idSolicitante string) ([]dto.HistorialEventoDTO, error)

	ListarAdmin(ctx context.Context, filter repository.EventoAdminFilter) (*dto.EventosPaginatedDTO, error)
	AdminActualizarEstado(ctx context.Context, idEvento, idModerador string, req dto.AdminUpdateEventoEstadoRequest) (*dto.EventoOrganizacionDTO, error)
	AdminEliminarEvento(ctx context.Context, idEvento, idModerador, motivo string) error
}

type eventoUseCase struct {
	eventoRepo  repository.EventoRepository
	orgRepo     repository.OrganizacionRepository
	usuarioRepo repository.UsuarioRepository
}

func NewEventoUseCase(
	eventoRepo repository.EventoRepository,
	orgRepo repository.OrganizacionRepository,
	usuarioRepo repository.UsuarioRepository,
) EventoUseCase {
	return &eventoUseCase{
		eventoRepo:  eventoRepo,
		orgRepo:     orgRepo,
		usuarioRepo: usuarioRepo,
	}
}

func parseEventTime(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, errors.New("fecha vacía")
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02T15:04", trimmed); err == nil {
		return t, nil
	}
	return time.Time{}, errors.New("formato de fecha inválido (usa RFC3339)")
}

// normalizeAndValidateHTTPURL garantiza que las URLs externas/imágenes usen únicamente http o https (evita esquemas javascript:/data:).
func normalizeAndValidateHTTPURL(raw string, required bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		if required {
			return "", errors.New("url requerida")
		}
		return "", nil
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", errors.New("debe ser una URL válida con http:// o https://")
	}
	return trimmed, nil
}

func formatOptTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func formatOptInt(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func formatCoords(lat, lng *float64) string {
	if lat == nil || lng == nil {
		return ""
	}
	return fmt.Sprintf("%.5f, %.5f", *lat, *lng)
}

func buildEventoDiff(before, after *entity.EventoOrganizacion) map[string]map[string]any {
	diff := make(map[string]map[string]any)
	add := func(field string, oldVal, newVal any) {
		diff[field] = map[string]any{"anterior": oldVal, "nuevo": newVal}
	}

	if before.Tipo != after.Tipo {
		add("tipo", before.Tipo, after.Tipo)
	}
	if before.Titulo != after.Titulo {
		add("titulo", before.Titulo, after.Titulo)
	}
	if before.Descripcion != after.Descripcion {
		add("descripcion", before.Descripcion, after.Descripcion)
	}
	if before.ImagenURL != after.ImagenURL {
		add("imagen_url", before.ImagenURL, after.ImagenURL)
	}
	if !before.FechaInicio.Equal(after.FechaInicio) {
		add("fecha_inicio", before.FechaInicio.UTC().Format(time.RFC3339), after.FechaInicio.UTC().Format(time.RFC3339))
	}
	if formatOptTime(before.FechaFin) != formatOptTime(after.FechaFin) {
		add("fecha_fin", formatOptTime(before.FechaFin), formatOptTime(after.FechaFin))
	}
	if before.EsGratuito != after.EsGratuito {
		add("es_gratuito", before.EsGratuito, after.EsGratuito)
	}
	if before.CostoReferencial != after.CostoReferencial {
		add("costo_referencial", before.CostoReferencial, after.CostoReferencial)
	}
	if formatOptInt(before.CuposTotales) != formatOptInt(after.CuposTotales) {
		add("cupos_totales", formatOptInt(before.CuposTotales), formatOptInt(after.CuposTotales))
	}
	if before.URLInscripcion != after.URLInscripcion {
		add("url_inscripcion", before.URLInscripcion, after.URLInscripcion)
	}
	if before.WhatsAppInfo != after.WhatsAppInfo {
		add("whatsapp_info", before.WhatsAppInfo, after.WhatsAppInfo)
	}
	if before.Direccion != after.Direccion {
		add("direccion", before.Direccion, after.Direccion)
	}
	if before.Distrito != after.Distrito {
		add("distrito", before.Distrito, after.Distrito)
	}
	if before.Departamento != after.Departamento {
		add("departamento", before.Departamento, after.Departamento)
	}
	if formatCoords(before.Latitud, before.Longitud) != formatCoords(after.Latitud, after.Longitud) {
		add("ubicacion_mapa", formatCoords(before.Latitud, before.Longitud), formatCoords(after.Latitud, after.Longitud))
	}
	if before.Estado != after.Estado {
		add("estado", before.Estado, after.Estado)
	}

	return diff
}

func buildHistorialEntry(idEvento, idUsuario, origen, accion string, cambios map[string]map[string]any) *entity.HistorialEventoOrganizacion {
	if cambios == nil {
		cambios = map[string]map[string]any{}
	}
	raw, err := json.Marshal(cambios)
	if err != nil {
		raw = []byte(`{}`)
	}
	return &entity.HistorialEventoOrganizacion{
		IDHistorialEvento: uuid.New().String(),
		IDEvento:          idEvento,
		IDUsuario:         idUsuario,
		Origen:            origen,
		Accion:            accion,
		Cambios:           raw,
	}
}

func (uc *eventoUseCase) isStaff(ctx context.Context, idUsuario string) bool {
	if idUsuario == "" || uc.usuarioRepo == nil {
		return false
	}
	u, err := uc.usuarioRepo.GetForAuth(ctx, idUsuario)
	if err != nil || u == nil {
		return false
	}
	return u.HasPermission("mod_contenido", "leer")
}

// validarCreadorOrganizacion verifica que la organización exista, esté aprobada y el usuario sea miembro autorizado (owner/admin/editor).
func (uc *eventoUseCase) validarCreadorOrganizacion(ctx context.Context, idOrganizacion, idUsuario string, requireApproved bool) (*entity.Organizacion, *entity.OrganizacionMiembro, error) {
	org, err := uc.orgRepo.GetByID(ctx, idOrganizacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrOrgNoEncontrada
		}
		return nil, nil, err
	}

	miembro, err := uc.orgRepo.GetMiembro(ctx, idOrganizacion, idUsuario)
	if err != nil || miembro == nil || !entity.IsValidOrgRol(miembro.Rol) {
		return nil, nil, ErrEventoNoAutorizado
	}

	if requireApproved && org.Estado != entity.OrgEstadoAprobado {
		return nil, nil, ErrEventoOrgNoAprobada
	}

	return org, miembro, nil
}

func (uc *eventoUseCase) CrearEvento(ctx context.Context, idOrganizacion, idUsuario string, req dto.CreateEventoOrganizacionRequest) (*dto.EventoOrganizacionDTO, error) {
	org, _, err := uc.validarCreadorOrganizacion(ctx, idOrganizacion, idUsuario, true)
	if err != nil {
		return nil, err
	}

	tipo := strings.ToLower(strings.TrimSpace(req.Tipo))
	if !entity.IsValidEventoTipo(tipo) {
		return nil, fmt.Errorf("%w: tipo debe ser esterilizacion, vacunacion, caritativo, adopcion u otro", ErrEventoDatosInvalidos)
	}

	titulo := strings.TrimSpace(req.Titulo)
	if len(titulo) < 3 || len(titulo) > 160 {
		return nil, fmt.Errorf("%w: el título debe tener entre 3 y 160 caracteres", ErrEventoDatosInvalidos)
	}

	imagenURL, err := normalizeAndValidateHTTPURL(req.ImagenURL, true)
	if err != nil {
		return nil, fmt.Errorf("%w: debes subir un afiche válido para el evento", ErrEventoDatosInvalidos)
	}

	urlInscripcion, err := normalizeAndValidateHTTPURL(req.URLInscripcion, false)
	if err != nil {
		return nil, fmt.Errorf("%w: el enlace de inscripción %v", ErrEventoDatosInvalidos, err)
	}

	fechaInicio, err := parseEventTime(req.FechaInicio)
	if err != nil {
		return nil, fmt.Errorf("%w: fecha de inicio inválida", ErrEventoDatosInvalidos)
	}
	if fechaInicio.Before(time.Now().Add(-24 * time.Hour)) {
		return nil, fmt.Errorf("%w: la fecha de inicio no puede ser anterior al día de hoy", ErrEventoDatosInvalidos)
	}

	var fechaFin *time.Time
	if req.FechaFin != nil && strings.TrimSpace(*req.FechaFin) != "" {
		parsedFin, finErr := parseEventTime(*req.FechaFin)
		if finErr != nil {
			return nil, fmt.Errorf("%w: fecha de cierre inválida", ErrEventoDatosInvalidos)
		}
		if parsedFin.Before(fechaInicio) {
			return nil, fmt.Errorf("%w: la fecha de fin no puede ser anterior a la de inicio", ErrEventoDatosInvalidos)
		}
		fechaFin = &parsedFin
	}

	costo := req.CostoReferencial
	if req.EsGratuito {
		costo = 0
	} else if costo < 0 {
		return nil, fmt.Errorf("%w: el costo referencial no puede ser negativo", ErrEventoDatosInvalidos)
	}

	if req.CuposTotales != nil && *req.CuposTotales <= 0 {
		return nil, fmt.Errorf("%w: los cupos totales deben ser mayores a cero", ErrEventoDatosInvalidos)
	}

	var geoPoint *entity.Point
	if req.Latitud != nil && req.Longitud != nil {
		geoPoint = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}

	direccion := strings.TrimSpace(req.Direccion)
	if direccion == "" {
		direccion = org.Direccion
	}
	distrito := strings.TrimSpace(req.Distrito)
	if distrito == "" {
		distrito = org.UbicacionTexto
	}
	whatsapp := strings.TrimSpace(req.WhatsAppInfo)
	if whatsapp == "" {
		whatsapp = org.WhatsApp
	}

	ev := &entity.EventoOrganizacion{
		IDEvento:         uuid.New().String(),
		IDOrganizacion:   org.IDOrganizacion,
		IDUsuarioAutor:   idUsuario,
		Tipo:             tipo,
		Titulo:           titulo,
		Descripcion:      strings.TrimSpace(req.Descripcion),
		ImagenURL:        imagenURL,
		FechaInicio:      fechaInicio,
		FechaFin:         fechaFin,
		EsGratuito:       req.EsGratuito,
		CostoReferencial: costo,
		CuposTotales:     req.CuposTotales,
		URLInscripcion:   urlInscripcion,
		WhatsAppInfo:     whatsapp,
		Direccion:        direccion,
		Departamento:     strings.TrimSpace(req.Departamento),
		Distrito:         distrito,
		Latitud:          req.Latitud,
		Longitud:         req.Longitud,
		Ubicacion:        geoPoint,
		Estado:           entity.EventoEstadoPublicado,
		Organizacion:     org,
	}

	historial := buildHistorialEntry(ev.IDEvento, idUsuario, "organizacion", entity.EventoAccionCreado, map[string]map[string]any{
		"titulo":            {"anterior": "", "nuevo": ev.Titulo},
		"fecha_inicio":      {"anterior": "", "nuevo": ev.FechaInicio.UTC().Format(time.RFC3339)},
		"es_gratuito":       {"anterior": nil, "nuevo": ev.EsGratuito},
		"costo_referencial": {"anterior": nil, "nuevo": ev.CostoReferencial},
	})
	if err := uc.eventoRepo.CreateWithHistorial(ctx, ev, historial); err != nil {
		return nil, err
	}

	res := dto.ToEventoOrganizacionDTO(ev)
	return &res, nil
}

func (uc *eventoUseCase) ListarEventos(ctx context.Context, filter repository.EventoFilter, idSolicitante string) (*dto.EventosPaginatedDTO, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 50 {
		filter.Limit = 20
	}

	if filter.IDOrganizacion != "" && filter.IncluirTodos && idSolicitante != "" {
		if _, err := uc.orgRepo.GetMiembro(ctx, filter.IDOrganizacion, idSolicitante); err != nil {
			filter.IncluirTodos = false
		}
	} else {
		filter.IncluirTodos = false
	}

	eventos, total, err := uc.eventoRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	data := make([]dto.EventoOrganizacionDTO, len(eventos))
	for i := range eventos {
		data[i] = dto.ToEventoOrganizacionDTO(&eventos[i])
	}

	return &dto.EventosPaginatedDTO{
		Data:  data,
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
	}, nil
}

func (uc *eventoUseCase) ObtenerPorID(ctx context.Context, idEvento, idSolicitante string) (*dto.EventoOrganizacionDTO, error) {
	ev, err := uc.eventoRepo.GetByID(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEventoNoEncontrado
		}
		return nil, err
	}

	isVisiblePublic := (ev.Estado == entity.EventoEstadoPublicado || ev.Estado == entity.EventoEstadoFinalizado) &&
		ev.Organizacion != nil &&
		ev.Organizacion.Estado == entity.OrgEstadoAprobado

	if !isVisiblePublic && !uc.isStaff(ctx, idSolicitante) {
		if idSolicitante == "" {
			return nil, ErrEventoNoEncontrado
		}
		if _, mErr := uc.orgRepo.GetMiembro(ctx, ev.IDOrganizacion, idSolicitante); mErr != nil {
			return nil, ErrEventoNoEncontrado
		}
	}

	res := dto.ToEventoOrganizacionDTO(ev)
	return &res, nil
}

func (uc *eventoUseCase) ActualizarEvento(ctx context.Context, idEvento, idUsuario string, req dto.UpdateEventoOrganizacionRequest) (*dto.EventoOrganizacionDTO, error) {
	ev, err := uc.eventoRepo.GetByID(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEventoNoEncontrado
		}
		return nil, err
	}

	org, _, err := uc.validarCreadorOrganizacion(ctx, ev.IDOrganizacion, idUsuario, false)
	if err != nil {
		return nil, err
	}

	if ev.Estado == entity.EventoEstadoFinalizado || ev.Estado == entity.EventoEstadoCancelado {
		return nil, fmt.Errorf("%w: no se puede editar un evento que ya fue %s", ErrEventoDatosInvalidos, ev.Estado)
	}

	// Copia de valores previos para calcular diff real
	before := *ev
	if ev.FechaFin != nil {
		t := *ev.FechaFin
		before.FechaFin = &t
	}
	if ev.CuposTotales != nil {
		v := *ev.CuposTotales
		before.CuposTotales = &v
	}
	if ev.Latitud != nil {
		v := *ev.Latitud
		before.Latitud = &v
	}
	if ev.Longitud != nil {
		v := *ev.Longitud
		before.Longitud = &v
	}

	if req.Tipo != nil {
		tipo := strings.ToLower(strings.TrimSpace(*req.Tipo))
		if !entity.IsValidEventoTipo(tipo) {
			return nil, fmt.Errorf("%w: tipo de evento inválido", ErrEventoDatosInvalidos)
		}
		ev.Tipo = tipo
	}
	if req.Titulo != nil {
		titulo := strings.TrimSpace(*req.Titulo)
		if len(titulo) < 3 || len(titulo) > 160 {
			return nil, fmt.Errorf("%w: el título debe tener entre 3 y 160 caracteres", ErrEventoDatosInvalidos)
		}
		ev.Titulo = titulo
	}
	if req.Descripcion != nil {
		ev.Descripcion = strings.TrimSpace(*req.Descripcion)
	}
	if req.ImagenURL != nil {
		cleanedImg, imgErr := normalizeAndValidateHTTPURL(*req.ImagenURL, true)
		if imgErr != nil {
			return nil, fmt.Errorf("%w: el afiche del evento es obligatorio y debe ser una URL válida", ErrEventoDatosInvalidos)
		}
		ev.ImagenURL = cleanedImg
	}
	if req.FechaInicio != nil {
		t, parseErr := parseEventTime(*req.FechaInicio)
		if parseErr != nil {
			return nil, fmt.Errorf("%w: fecha de inicio inválida", ErrEventoDatosInvalidos)
		}
		ev.FechaInicio = t
	}
	if req.FechaFin != nil {
		if strings.TrimSpace(*req.FechaFin) == "" {
			ev.FechaFin = nil
		} else {
			t, parseErr := parseEventTime(*req.FechaFin)
			if parseErr != nil || t.Before(ev.FechaInicio) {
				return nil, fmt.Errorf("%w: fecha de fin inválida", ErrEventoDatosInvalidos)
			}
			ev.FechaFin = &t
		}
	}
	if req.EsGratuito != nil {
		ev.EsGratuito = *req.EsGratuito
		if ev.EsGratuito {
			ev.CostoReferencial = 0
		}
	}
	if req.CostoReferencial != nil && !ev.EsGratuito {
		if *req.CostoReferencial < 0 {
			return nil, fmt.Errorf("%w: el costo no puede ser negativo", ErrEventoDatosInvalidos)
		}
		ev.CostoReferencial = *req.CostoReferencial
	}
	if req.CuposTotales != nil {
		if *req.CuposTotales <= 0 {
			return nil, fmt.Errorf("%w: cupos inválidos", ErrEventoDatosInvalidos)
		}
		ev.CuposTotales = req.CuposTotales
	}
	if req.URLInscripcion != nil {
		cleanedURL, urlErr := normalizeAndValidateHTTPURL(*req.URLInscripcion, false)
		if urlErr != nil {
			return nil, fmt.Errorf("%w: el enlace de inscripción %v", ErrEventoDatosInvalidos, urlErr)
		}
		ev.URLInscripcion = cleanedURL
	}
	if req.WhatsAppInfo != nil {
		ev.WhatsAppInfo = strings.TrimSpace(*req.WhatsAppInfo)
	}
	if req.Direccion != nil {
		ev.Direccion = strings.TrimSpace(*req.Direccion)
	}
	if req.Departamento != nil {
		ev.Departamento = strings.TrimSpace(*req.Departamento)
	}
	if req.Distrito != nil {
		ev.Distrito = strings.TrimSpace(*req.Distrito)
	}
	if req.Latitud != nil && req.Longitud != nil {
		ev.Latitud = req.Latitud
		ev.Longitud = req.Longitud
		ev.Ubicacion = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}
	if req.Estado != nil {
		estado := strings.ToLower(strings.TrimSpace(*req.Estado))
		if !entity.IsValidEventoEstado(estado) {
			return nil, fmt.Errorf("%w: estado de evento inválido", ErrEventoDatosInvalidos)
		}
		if estado == entity.EventoEstadoPublicado && org.Estado != entity.OrgEstadoAprobado {
			return nil, ErrEventoOrgNoAprobada
		}
		ev.Estado = estado
	}

	diff := buildEventoDiff(&before, ev)
	if len(diff) == 0 {
		ev.Organizacion = org
		res := dto.ToEventoOrganizacionDTO(ev)
		return &res, nil
	}

	now := time.Now()
	accion := entity.EventoAccionEditado
	if len(diff) == 1 {
		if _, onlyEstado := diff["estado"]; onlyEstado {
			accion = entity.EventoAccionEstado
		}
	}
	if accion == entity.EventoAccionEditado {
		ev.EditadoEn = &now
	}

	historial := buildHistorialEntry(ev.IDEvento, idUsuario, "organizacion", accion, diff)
	if err := uc.eventoRepo.UpdateWithHistorial(ctx, ev, historial); err != nil {
		return nil, err
	}

	ev.Organizacion = org
	res := dto.ToEventoOrganizacionDTO(ev)
	return &res, nil
}

func (uc *eventoUseCase) EliminarEvento(ctx context.Context, idEvento, idUsuario string) error {
	ev, err := uc.eventoRepo.GetByID(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEventoNoEncontrado
		}
		return err
	}

	_, miembro, err := uc.validarCreadorOrganizacion(ctx, ev.IDOrganizacion, idUsuario, false)
	if err != nil {
		return err
	}
	if miembro.Rol == entity.OrgRolEditor && ev.IDUsuarioAutor != idUsuario {
		return ErrEventoNoAutorizado
	}

	historial := buildHistorialEntry(idEvento, idUsuario, "organizacion", entity.EventoAccionEliminado, map[string]map[string]any{
		"estado": {"anterior": ev.Estado, "nuevo": "eliminado"},
	})
	return uc.eventoRepo.SoftDeleteWithHistorial(ctx, idEvento, historial)
}

func (uc *eventoUseCase) ObtenerHistorial(ctx context.Context, idEvento, idSolicitante string) ([]dto.HistorialEventoDTO, error) {
	ev, err := uc.eventoRepo.GetByIDIncludingDeleted(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEventoNoEncontrado
		}
		return nil, err
	}

	isStaff := uc.isStaff(ctx, idSolicitante)
	isMember := false
	if idSolicitante != "" {
		if _, mErr := uc.orgRepo.GetMiembro(ctx, ev.IDOrganizacion, idSolicitante); mErr == nil {
			isMember = true
		}
	}

	isVisiblePublic := ev.Eliminado == 0 &&
		(ev.Estado == entity.EventoEstadoPublicado || ev.Estado == entity.EventoEstadoFinalizado) &&
		ev.Organizacion != nil &&
		ev.Organizacion.Estado == entity.OrgEstadoAprobado

	if !isVisiblePublic && !isStaff && !isMember {
		return nil, ErrEventoNoEncontrado
	}

	entries, err := uc.eventoRepo.ListHistorial(ctx, idEvento)
	if err != nil {
		return nil, err
	}

	orgNombre := ""
	if ev.Organizacion != nil {
		orgNombre = ev.Organizacion.Nombre
	}

	includeUserDetail := isStaff || isMember
	res := make([]dto.HistorialEventoDTO, len(entries))
	for i := range entries {
		res[i] = dto.ToHistorialEventoDTO(&entries[i], orgNombre, includeUserDetail)
	}
	return res, nil
}

func (uc *eventoUseCase) ListarAdmin(ctx context.Context, filter repository.EventoAdminFilter) (*dto.EventosPaginatedDTO, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 50 {
		filter.Limit = 30
	}

	eventos, total, err := uc.eventoRepo.ListAdmin(ctx, filter)
	if err != nil {
		return nil, err
	}

	data := make([]dto.EventoOrganizacionDTO, len(eventos))
	for i := range eventos {
		data[i] = dto.ToEventoOrganizacionDTO(&eventos[i])
	}

	return &dto.EventosPaginatedDTO{
		Data:  data,
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
	}, nil
}

func (uc *eventoUseCase) AdminActualizarEstado(ctx context.Context, idEvento, idModerador string, req dto.AdminUpdateEventoEstadoRequest) (*dto.EventoOrganizacionDTO, error) {
	ev, err := uc.eventoRepo.GetByID(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEventoNoEncontrado
		}
		return nil, err
	}

	estado := strings.ToLower(strings.TrimSpace(req.Estado))
	if !entity.IsValidEventoEstado(estado) {
		return nil, fmt.Errorf("%w: estado inválido", ErrEventoDatosInvalidos)
	}

	anterior := ev.Estado
	ev.Estado = estado
	cambios := map[string]map[string]any{
		"estado": {"anterior": anterior, "nuevo": estado},
	}
	if motivo := strings.TrimSpace(req.Motivo); motivo != "" {
		cambios["motivo_moderacion"] = map[string]any{"anterior": "", "nuevo": motivo}
	}
	historial := buildHistorialEntry(ev.IDEvento, idModerador, "moderacion", entity.EventoAccionEstado, cambios)
	if err := uc.eventoRepo.UpdateWithHistorial(ctx, ev, historial); err != nil {
		return nil, err
	}

	res := dto.ToEventoOrganizacionDTO(ev)
	return &res, nil
}

func (uc *eventoUseCase) AdminEliminarEvento(ctx context.Context, idEvento, idModerador, motivo string) error {
	ev, err := uc.eventoRepo.GetByID(ctx, idEvento)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEventoNoEncontrado
		}
		return err
	}

	cambios := map[string]map[string]any{
		"estado": {"anterior": ev.Estado, "nuevo": "eliminado"},
	}
	if m := strings.TrimSpace(motivo); m != "" {
		cambios["motivo_moderacion"] = map[string]any{"anterior": "", "nuevo": m}
	}
	historial := buildHistorialEntry(idEvento, idModerador, "moderacion", entity.EventoAccionEliminado, cambios)
	return uc.eventoRepo.SoftDeleteWithHistorial(ctx, idEvento, historial)
}
