package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrOrgDatosInvalidos        = errors.New("datos de organización inválidos")
	ErrOrgNoEncontrada          = errors.New("organización no encontrada")
	ErrOrgNoAutorizada          = errors.New("no tienes permiso para administrar esta organización")
	ErrOrgSolicitudPendiente    = errors.New("ya tienes una solicitud de organización pendiente de revisión")
	ErrOrgLimiteAlcanzado       = errors.New("has alcanzado el máximo de organizaciones permitidas por cuenta")
	ErrOrgAccionInvalida        = errors.New("acción de revisión inválida (usa aprobar, rechazar o suspender)")
	ErrOrgRolInvalido            = errors.New("rol de miembro inválido (usa admin o editor)")
	ErrOrgNoPuedeRemoverOwner    = errors.New("no se puede eliminar al propietario de la organización; transfiere la propiedad primero")
	ErrOrgUsuarioNoEncontrado    = errors.New("el usuario indicado no existe")
	ErrOrgNoAprobada             = errors.New("la organización debe estar aprobada para gestionar el equipo")
	ErrOrgYaEsMiembro            = errors.New("este usuario ya forma parte del equipo de la organización")
	ErrOrgInvitacionPendiente    = errors.New("este usuario ya tiene una invitación pendiente")
	ErrOrgInvitacionNoEncontrada = errors.New("invitación no encontrada")
	ErrOrgInvitacionYaResuelta   = errors.New("esta invitación ya fue respondida o cancelada")
)

const maxOrganizacionesPorUsuario = 3

var slugNonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

type OrganizacionUseCase interface {
	CrearSolicitud(ctx context.Context, idUsuario string, req dto.CreateOrganizacionSolicitudRequest) (*dto.OrganizacionDTO, error)
	ListarMisOrganizaciones(ctx context.Context, idUsuario string) ([]dto.OrganizacionDTO, error)
	ListarPublicas(ctx context.Context, filter repository.OrganizacionPublicFilter) (*dto.OrganizacionesPaginatedDTO, error)
	ObtenerPorSlug(ctx context.Context, slug, idSolicitante string) (*dto.OrganizacionDTO, error)
	Actualizar(ctx context.Context, idOrganizacion, idUsuario string, req dto.UpdateOrganizacionRequest) (*dto.OrganizacionDTO, error)
	ListarMiembros(ctx context.Context, idOrganizacion, idUsuario string) ([]dto.OrganizacionMiembroDTO, error)
	AgregarMiembro(ctx context.Context, idOrganizacion, idActor string, req dto.UpsertMiembroRequest) (*dto.OrganizacionMiembroDTO, error)
	ActualizarRolMiembro(ctx context.Context, idOrganizacion, idActor, idTarget, rol string) (*dto.OrganizacionMiembroDTO, error)
	EliminarMiembro(ctx context.Context, idOrganizacion, idActor, idTarget string) error
	TransferirPropiedad(ctx context.Context, idOrganizacion, idActor, idNuevoOwner string) error

	InvitarMiembro(ctx context.Context, idOrganizacion, idActor string, req dto.InvitarMiembroRequest) (*dto.OrganizacionInvitacionDTO, error)
	ListarInvitacionesOrganizacion(ctx context.Context, idOrganizacion, idActor string) ([]dto.OrganizacionInvitacionDTO, error)
	CancelarInvitacion(ctx context.Context, idOrganizacion, idActor, idInvitacion string) error
	ListarMisInvitaciones(ctx context.Context, idUsuario string) ([]dto.OrganizacionInvitacionDTO, error)
	ObtenerInvitacion(ctx context.Context, idInvitacion, idUsuario string) (*dto.OrganizacionInvitacionDTO, error)
	ResponderInvitacion(ctx context.Context, idInvitacion, idUsuario string, aceptar bool) (*dto.OrganizacionInvitacionDTO, error)

	ListarAdmin(ctx context.Context, estado string, page, limit int) (*dto.OrganizacionesPaginatedDTO, error)
	RevisarSolicitud(ctx context.Context, idOrganizacion, idModerador string, req dto.RevisarOrganizacionRequest) (*dto.OrganizacionDTO, error)
}

type organizacionUseCase struct {
	repo        repository.OrganizacionRepository
	usuarioRepo repository.UsuarioRepository
	notifUC     NotificacionUseCase
}

func NewOrganizacionUseCase(
	repo repository.OrganizacionRepository,
	usuarioRepo repository.UsuarioRepository,
	notifUC NotificacionUseCase,
) OrganizacionUseCase {
	return &organizacionUseCase{
		repo:        repo,
		usuarioRepo: usuarioRepo,
		notifUC:     notifUC,
	}
}

func sanitizeSlug(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	)
	s = replacer.Replace(s)
	s = slugNonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "organizacion"
	}
	if len(s) > 120 {
		s = strings.TrimRight(s[:120], "-")
	}
	return s
}

func cleanActividades(raw []string) entity.StringList {
	seen := make(map[string]struct{}, len(raw))
	out := make(entity.StringList, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || len(trimmed) > 80 {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
		if len(out) >= 10 {
			break
		}
	}
	return out
}

func (uc *organizacionUseCase) generateUniqueSlug(ctx context.Context, nombre string) (string, error) {
	base := sanitizeSlug(nombre)
	exists, err := uc.repo.ExistsSlug(ctx, base)
	if err != nil {
		return "", err
	}
	if !exists {
		return base, nil
	}
	for i := 0; i < 6; i++ {
		candidate := fmt.Sprintf("%s-%s", base, uuid.New().String()[:6])
		exists, err = uc.repo.ExistsSlug(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().Unix()), nil
}

func (uc *organizacionUseCase) CrearSolicitud(ctx context.Context, idUsuario string, req dto.CreateOrganizacionSolicitudRequest) (*dto.OrganizacionDTO, error) {
	tipo := strings.ToLower(strings.TrimSpace(req.Tipo))
	if !entity.IsValidOrgTipo(tipo) {
		return nil, fmt.Errorf("%w: tipo debe ser veterinaria, albergue o rescatista", ErrOrgDatosInvalidos)
	}

	nombre := strings.TrimSpace(req.Nombre)
	if len(nombre) < 2 || len(nombre) > 150 {
		return nil, fmt.Errorf("%w: el nombre debe tener entre 2 y 150 caracteres", ErrOrgDatosInvalidos)
	}

	ubicacionTexto := strings.TrimSpace(req.UbicacionTexto)
	if ubicacionTexto == "" {
		parts := make([]string, 0, 3)
		for _, p := range []string{req.Distrito, req.Provincia, req.Departamento} {
			if t := strings.TrimSpace(p); t != "" {
				parts = append(parts, t)
			}
		}
		ubicacionTexto = strings.Join(parts, ", ")
	}
	if ubicacionTexto == "" {
		return nil, fmt.Errorf("%w: indica la ciudad o distrito donde operan", ErrOrgDatosInvalidos)
	}

	whatsapp := strings.TrimSpace(req.WhatsApp)
	emailContacto := strings.TrimSpace(req.EmailContacto)
	if whatsapp == "" && emailContacto == "" {
		return nil, fmt.Errorf("%w: ingresa al menos un WhatsApp o correo de contacto", ErrOrgDatosInvalidos)
	}

	redSocialURL, err := normalizeAndValidateHTTPURL(req.RedSocialURL, false)
	if err != nil {
		return nil, fmt.Errorf("%w: el enlace de red social %v", ErrOrgDatosInvalidos, err)
	}

	actividades := cleanActividades(req.Actividades)
	if len(actividades) == 0 {
		return nil, fmt.Errorf("%w: selecciona al menos una actividad", ErrOrgDatosInvalidos)
	}

	// Antispam: máximo 1 solicitud pendiente simultánea y tope de organizaciones por cuenta
	pendientes, err := uc.repo.CountPendientesByUsuario(ctx, idUsuario)
	if err != nil {
		return nil, err
	}
	if pendientes > 0 {
		return nil, ErrOrgSolicitudPendiente
	}

	activas, err := uc.repo.CountActivasByUsuario(ctx, idUsuario)
	if err != nil {
		return nil, err
	}
	if activas >= maxOrganizacionesPorUsuario {
		return nil, ErrOrgLimiteAlcanzado
	}

	slug, err := uc.generateUniqueSlug(ctx, nombre)
	if err != nil {
		return nil, err
	}

	var geoPoint *entity.Point
	if req.Latitud != nil && req.Longitud != nil {
		geoPoint = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}

	org := &entity.Organizacion{
		IDOrganizacion:   uuid.New().String(),
		IDUsuarioCreador: idUsuario,
		Tipo:             tipo,
		Nombre:           nombre,
		Slug:             slug,
		Descripcion:      strings.TrimSpace(req.Descripcion),
		RUC:              strings.TrimSpace(req.RUC),
		WhatsApp:         whatsapp,
		EmailContacto:    emailContacto,
		RedSocialURL:     redSocialURL,
		Actividades:      actividades,
		Horarios:         json.RawMessage(`{}`),
		Departamento:     strings.TrimSpace(req.Departamento),
		Provincia:        strings.TrimSpace(req.Provincia),
		Distrito:         strings.TrimSpace(req.Distrito),
		UbicacionTexto:   ubicacionTexto,
		Direccion:        strings.TrimSpace(req.Direccion),
		Latitud:          req.Latitud,
		Longitud:         req.Longitud,
		Ubicacion:        geoPoint,
		Estado:           entity.OrgEstadoPendiente,
		Verificada:       false,
		MiRol:            entity.OrgRolOwner,
	}

	owner := &entity.OrganizacionMiembro{
		IDOrganizacion: org.IDOrganizacion,
		IDUsuario:      idUsuario,
		Rol:            entity.OrgRolOwner,
	}

	if err := uc.repo.CreateWithOwner(ctx, org, owner); err != nil {
		return nil, err
	}

	res := dto.ToOrganizacionDTO(org)
	return &res, nil
}

func (uc *organizacionUseCase) ListarMisOrganizaciones(ctx context.Context, idUsuario string) ([]dto.OrganizacionDTO, error) {
	orgs, err := uc.repo.ListByUsuario(ctx, idUsuario)
	if err != nil {
		return nil, err
	}
	res := make([]dto.OrganizacionDTO, len(orgs))
	for i := range orgs {
		res[i] = dto.ToOrganizacionDTO(&orgs[i])
	}
	return res, nil
}

func (uc *organizacionUseCase) ListarPublicas(ctx context.Context, filter repository.OrganizacionPublicFilter) (*dto.OrganizacionesPaginatedDTO, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 50 {
		filter.Limit = 20
	}
	orgs, total, err := uc.repo.ListPublicas(ctx, filter)
	if err != nil {
		return nil, err
	}
	data := make([]dto.OrganizacionDTO, len(orgs))
	for i := range orgs {
		data[i] = dto.ToOrganizacionDTO(&orgs[i])
	}
	return &dto.OrganizacionesPaginatedDTO{
		Data:  data,
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
	}, nil
}

func (uc *organizacionUseCase) ObtenerPorSlug(ctx context.Context, slug, idSolicitante string) (*dto.OrganizacionDTO, error) {
	trimmed := strings.TrimSpace(slug)
	org, err := uc.repo.GetBySlug(ctx, trimmed)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if _, parseErr := uuid.Parse(trimmed); parseErr == nil {
				org, err = uc.repo.GetByID(ctx, trimmed)
			}
		}
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrOrgNoEncontrada
			}
			return nil, err
		}
	}

	if idSolicitante != "" {
		if miembro, mErr := uc.repo.GetMiembro(ctx, org.IDOrganizacion, idSolicitante); mErr == nil && miembro != nil {
			org.MiRol = miembro.Rol
		}
	}

	if org.Estado != entity.OrgEstadoAprobado && org.MiRol == "" {
		return nil, ErrOrgNoEncontrada
	}

	res := dto.ToOrganizacionDTO(org)
	return &res, nil
}

func (uc *organizacionUseCase) Actualizar(ctx context.Context, idOrganizacion, idUsuario string, req dto.UpdateOrganizacionRequest) (*dto.OrganizacionDTO, error) {
	org, err := uc.repo.GetByID(ctx, idOrganizacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrgNoEncontrada
		}
		return nil, err
	}

	miembro, err := uc.repo.GetMiembro(ctx, idOrganizacion, idUsuario)
	if err != nil || (miembro.Rol != entity.OrgRolOwner && miembro.Rol != entity.OrgRolAdmin) {
		return nil, ErrOrgNoAutorizada
	}

	if req.Nombre != nil {
		nombre := strings.TrimSpace(*req.Nombre)
		if len(nombre) < 2 || len(nombre) > 150 {
			return nil, fmt.Errorf("%w: el nombre debe tener entre 2 y 150 caracteres", ErrOrgDatosInvalidos)
		}
		org.Nombre = nombre
	}
	if req.Descripcion != nil {
		org.Descripcion = strings.TrimSpace(*req.Descripcion)
	}
	if req.LogoURL != nil {
		cleaned, urlErr := normalizeAndValidateHTTPURL(*req.LogoURL, false)
		if urlErr != nil {
			return nil, fmt.Errorf("%w: logo_url %v", ErrOrgDatosInvalidos, urlErr)
		}
		org.LogoURL = cleaned
	}
	if req.PortadaURL != nil {
		cleaned, urlErr := normalizeAndValidateHTTPURL(*req.PortadaURL, false)
		if urlErr != nil {
			return nil, fmt.Errorf("%w: portada_url %v", ErrOrgDatosInvalidos, urlErr)
		}
		org.PortadaURL = cleaned
	}
	if req.RUC != nil {
		org.RUC = strings.TrimSpace(*req.RUC)
	}
	if req.WhatsApp != nil {
		org.WhatsApp = strings.TrimSpace(*req.WhatsApp)
	}
	if req.EmailContacto != nil {
		org.EmailContacto = strings.TrimSpace(*req.EmailContacto)
	}
	if req.RedSocialURL != nil {
		cleaned, urlErr := normalizeAndValidateHTTPURL(*req.RedSocialURL, false)
		if urlErr != nil {
			return nil, fmt.Errorf("%w: red_social_url %v", ErrOrgDatosInvalidos, urlErr)
		}
		org.RedSocialURL = cleaned
	}
	if req.Actividades != nil {
		org.Actividades = cleanActividades(*req.Actividades)
	}
	if req.Horarios != nil && len(*req.Horarios) > 0 {
		org.Horarios = *req.Horarios
	}
	if req.Departamento != nil {
		org.Departamento = strings.TrimSpace(*req.Departamento)
	}
	if req.Provincia != nil {
		org.Provincia = strings.TrimSpace(*req.Provincia)
	}
	if req.Distrito != nil {
		org.Distrito = strings.TrimSpace(*req.Distrito)
	}
	if req.UbicacionTexto != nil {
		org.UbicacionTexto = strings.TrimSpace(*req.UbicacionTexto)
	}
	if req.Direccion != nil {
		org.Direccion = strings.TrimSpace(*req.Direccion)
	}
	if req.Latitud != nil && req.Longitud != nil {
		org.Latitud = req.Latitud
		org.Longitud = req.Longitud
		org.Ubicacion = &entity.Point{Lat: *req.Latitud, Lng: *req.Longitud}
	}

	if err := uc.repo.Update(ctx, org); err != nil {
		return nil, err
	}

	org.MiRol = miembro.Rol
	res := dto.ToOrganizacionDTO(org)
	return &res, nil
}

func (uc *organizacionUseCase) ListarMiembros(ctx context.Context, idOrganizacion, idUsuario string) ([]dto.OrganizacionMiembroDTO, error) {
	if _, err := uc.repo.GetMiembro(ctx, idOrganizacion, idUsuario); err != nil {
		return nil, ErrOrgNoAutorizada
	}
	list, err := uc.repo.ListMiembros(ctx, idOrganizacion)
	if err != nil {
		return nil, err
	}
	res := make([]dto.OrganizacionMiembroDTO, len(list))
	for i := range list {
		res[i] = dto.ToOrganizacionMiembroDTO(&list[i])
	}
	return res, nil
}

func (uc *organizacionUseCase) AgregarMiembro(ctx context.Context, idOrganizacion, idActor string, req dto.UpsertMiembroRequest) (*dto.OrganizacionMiembroDTO, error) {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || actor.Rol != entity.OrgRolOwner {
		return nil, ErrOrgNoAutorizada
	}

	rol := strings.ToLower(strings.TrimSpace(req.Rol))
	if rol != entity.OrgRolAdmin && rol != entity.OrgRolEditor {
		return nil, ErrOrgRolInvalido
	}

	if _, err := uuid.Parse(req.IDUsuario); err != nil {
		return nil, ErrOrgUsuarioNoEncontrado
	}
	targetUser, err := uc.usuarioRepo.GetBasicByID(ctx, req.IDUsuario)
	if err != nil || targetUser == nil {
		return nil, ErrOrgUsuarioNoEncontrado
	}

	if req.IDUsuario == idActor {
		return nil, ErrOrgNoPuedeRemoverOwner
	}

	miembro := &entity.OrganizacionMiembro{
		IDOrganizacion: idOrganizacion,
		IDUsuario:      req.IDUsuario,
		Rol:            rol,
		Usuario:        targetUser,
	}
	if err := uc.repo.UpsertMiembro(ctx, miembro); err != nil {
		return nil, err
	}

	res := dto.ToOrganizacionMiembroDTO(miembro)
	return &res, nil
}

func (uc *organizacionUseCase) ActualizarRolMiembro(ctx context.Context, idOrganizacion, idActor, idTarget, rolRaw string) (*dto.OrganizacionMiembroDTO, error) {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || actor.Rol != entity.OrgRolOwner {
		return nil, ErrOrgNoAutorizada
	}

	rol := strings.ToLower(strings.TrimSpace(rolRaw))
	if rol != entity.OrgRolAdmin && rol != entity.OrgRolEditor {
		return nil, ErrOrgRolInvalido
	}

	if idTarget == idActor {
		return nil, ErrOrgNoPuedeRemoverOwner
	}

	targetMiembro, err := uc.repo.GetMiembro(ctx, idOrganizacion, idTarget)
	if err != nil || targetMiembro == nil {
		return nil, ErrOrgUsuarioNoEncontrado
	}
	if targetMiembro.Rol == entity.OrgRolOwner {
		return nil, ErrOrgNoPuedeRemoverOwner
	}

	targetUser, _ := uc.usuarioRepo.GetBasicByID(ctx, idTarget)
	updated := &entity.OrganizacionMiembro{
		IDOrganizacion: idOrganizacion,
		IDUsuario:      idTarget,
		Rol:            rol,
		CreadoEn:       targetMiembro.CreadoEn,
		Usuario:        targetUser,
	}
	if err := uc.repo.UpsertMiembro(ctx, updated); err != nil {
		return nil, err
	}

	if uc.notifUC != nil {
		if org, oErr := uc.repo.GetByID(ctx, idOrganizacion); oErr == nil && org != nil {
			rolLabel := "editor"
			if rol == entity.OrgRolAdmin {
				rolLabel = "administrador"
			}
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   idTarget,
				IDActor:     idActor,
				Tipo:        entity.NotifTipoOrganizacion,
				Mensaje:     fmt.Sprintf("Tu rol en %s fue actualizado a %s.", org.Nombre, rolLabel),
				EntidadTipo: entity.NotifEntidadOrganizacion,
				IDEntidad:   org.IDOrganizacion,
			})
		}
	}

	res := dto.ToOrganizacionMiembroDTO(updated)
	return &res, nil
}

func (uc *organizacionUseCase) EliminarMiembro(ctx context.Context, idOrganizacion, idActor, idTarget string) error {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || actor == nil {
		return ErrOrgNoAutorizada
	}
	target, err := uc.repo.GetMiembro(ctx, idOrganizacion, idTarget)
	if err != nil || target == nil {
		return ErrOrgUsuarioNoEncontrado
	}
	if target.Rol == entity.OrgRolOwner {
		return ErrOrgNoPuedeRemoverOwner
	}

	// Auto-salida permitida para admin y editor; expulsión según jerarquía
	if idActor != idTarget {
		switch actor.Rol {
		case entity.OrgRolOwner:
			// Puede remover a admin y editor
		case entity.OrgRolAdmin:
			if target.Rol != entity.OrgRolEditor {
				return ErrOrgNoAutorizada
			}
		default:
			return ErrOrgNoAutorizada
		}
	}

	if err := uc.repo.RemoveMiembro(ctx, idOrganizacion, idTarget); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOrgUsuarioNoEncontrado
		}
		return err
	}
	return nil
}

func (uc *organizacionUseCase) TransferirPropiedad(ctx context.Context, idOrganizacion, idActor, idNuevoOwner string) error {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || actor.Rol != entity.OrgRolOwner {
		return ErrOrgNoAutorizada
	}
	if idNuevoOwner == idActor {
		return fmt.Errorf("%w: ya eres el propietario de esta organización", ErrOrgDatosInvalidos)
	}
	target, err := uc.repo.GetMiembro(ctx, idOrganizacion, idNuevoOwner)
	if err != nil || target == nil {
		return fmt.Errorf("%w: el nuevo propietario debe ser miembro actual del equipo", ErrOrgUsuarioNoEncontrado)
	}

	if err := uc.repo.TransferirPropiedadTx(ctx, idOrganizacion, idActor, idNuevoOwner); err != nil {
		return err
	}

	if uc.notifUC != nil {
		if org, oErr := uc.repo.GetByID(ctx, idOrganizacion); oErr == nil && org != nil {
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   idNuevoOwner,
				IDActor:     idActor,
				Tipo:        entity.NotifTipoOrganizacion,
				Mensaje:     fmt.Sprintf("Ahora eres el propietario de %s.", org.Nombre),
				EntidadTipo: entity.NotifEntidadOrganizacion,
				IDEntidad:   org.IDOrganizacion,
			})
		}
	}
	return nil
}

func (uc *organizacionUseCase) InvitarMiembro(ctx context.Context, idOrganizacion, idActor string, req dto.InvitarMiembroRequest) (*dto.OrganizacionInvitacionDTO, error) {
	org, err := uc.repo.GetByID(ctx, idOrganizacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrgNoEncontrada
		}
		return nil, err
	}
	if org.Estado != entity.OrgEstadoAprobado {
		return nil, ErrOrgNoAprobada
	}

	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || (actor.Rol != entity.OrgRolOwner && actor.Rol != entity.OrgRolAdmin) {
		return nil, ErrOrgNoAutorizada
	}

	rol := strings.ToLower(strings.TrimSpace(req.Rol))
	if rol != entity.OrgRolAdmin && rol != entity.OrgRolEditor {
		return nil, ErrOrgRolInvalido
	}
	if actor.Rol == entity.OrgRolAdmin && rol != entity.OrgRolEditor {
		return nil, fmt.Errorf("%w: solo el propietario puede invitar administradores", ErrOrgNoAutorizada)
	}

	var targetUser *entity.Usuario
	idTarget := strings.TrimSpace(req.IDUsuario)
	emailTarget := strings.ToLower(strings.TrimSpace(req.Email))

	if idTarget != "" {
		if _, parseErr := uuid.Parse(idTarget); parseErr != nil {
			return nil, ErrOrgUsuarioNoEncontrado
		}
		targetUser, err = uc.usuarioRepo.GetBasicByID(ctx, idTarget)
		if err != nil || targetUser == nil {
			return nil, ErrOrgUsuarioNoEncontrado
		}
	} else if emailTarget != "" {
		targetUser, err = uc.usuarioRepo.GetByEmail(ctx, emailTarget)
		if err != nil || targetUser == nil {
			return nil, ErrOrgUsuarioNoEncontrado
		}
	} else {
		return nil, fmt.Errorf("%w: indica un usuario o correo electrónico", ErrOrgDatosInvalidos)
	}

	if targetUser.IDUsuario == idActor {
		return nil, ErrOrgYaEsMiembro
	}
	if existing, mErr := uc.repo.GetMiembro(ctx, idOrganizacion, targetUser.IDUsuario); mErr == nil && existing != nil {
		return nil, ErrOrgYaEsMiembro
	}
	if pending, pErr := uc.repo.GetInvitacionPendiente(ctx, idOrganizacion, targetUser.IDUsuario); pErr == nil && pending != nil {
		return nil, ErrOrgInvitacionPendiente
	}

	actorUser, _ := uc.usuarioRepo.GetBasicByID(ctx, idActor)
	inv := &entity.OrganizacionInvitacion{
		IDInvitacion:       uuid.New().String(),
		IDOrganizacion:     idOrganizacion,
		IDUsuario:          targetUser.IDUsuario,
		InvitadoPor:        idActor,
		Rol:                rol,
		Estado:             entity.OrgInvitacionPendiente,
		Organizacion:       org,
		Usuario:            targetUser,
		InvitadoPorUsuario: actorUser,
	}

	if err := uc.repo.CreateInvitacion(ctx, inv); err != nil {
		return nil, err
	}

	if uc.notifUC != nil {
		rolLabel := "editor"
		if rol == entity.OrgRolAdmin {
			rolLabel = "administrador"
		}
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   targetUser.IDUsuario,
			IDActor:     idActor,
			Tipo:        entity.NotifTipoOrganizacionInvitacion,
			Mensaje:     fmt.Sprintf("te invitó a unirte a %s como %s.", org.Nombre, rolLabel),
			EntidadTipo: entity.NotifEntidadOrganizacionInvitacion,
			IDEntidad:   inv.IDInvitacion,
		})
	}

	res := dto.ToOrganizacionInvitacionDTO(inv)
	return &res, nil
}

func (uc *organizacionUseCase) ListarInvitacionesOrganizacion(ctx context.Context, idOrganizacion, idActor string) ([]dto.OrganizacionInvitacionDTO, error) {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || (actor.Rol != entity.OrgRolOwner && actor.Rol != entity.OrgRolAdmin) {
		return nil, ErrOrgNoAutorizada
	}

	list, err := uc.repo.ListInvitacionesByOrganizacion(ctx, idOrganizacion)
	if err != nil {
		return nil, err
	}
	res := make([]dto.OrganizacionInvitacionDTO, len(list))
	for i := range list {
		res[i] = dto.ToOrganizacionInvitacionDTO(&list[i])
	}
	return res, nil
}

func (uc *organizacionUseCase) CancelarInvitacion(ctx context.Context, idOrganizacion, idActor, idInvitacion string) error {
	actor, err := uc.repo.GetMiembro(ctx, idOrganizacion, idActor)
	if err != nil || (actor.Rol != entity.OrgRolOwner && actor.Rol != entity.OrgRolAdmin) {
		return ErrOrgNoAutorizada
	}

	inv, err := uc.repo.GetInvitacionByID(ctx, idInvitacion)
	if err != nil || inv == nil || inv.IDOrganizacion != idOrganizacion {
		return ErrOrgInvitacionNoEncontrada
	}
	if inv.Estado != entity.OrgInvitacionPendiente {
		return ErrOrgInvitacionYaResuelta
	}
	if actor.Rol == entity.OrgRolAdmin && inv.Rol == entity.OrgRolAdmin && inv.InvitadoPor != idActor {
		return ErrOrgNoAutorizada
	}

	return uc.repo.UpdateInvitacionEstado(ctx, idInvitacion, entity.OrgInvitacionCancelada)
}

func (uc *organizacionUseCase) ListarMisInvitaciones(ctx context.Context, idUsuario string) ([]dto.OrganizacionInvitacionDTO, error) {
	list, err := uc.repo.ListInvitacionesPendientesByUsuario(ctx, idUsuario)
	if err != nil {
		return nil, err
	}
	res := make([]dto.OrganizacionInvitacionDTO, len(list))
	for i := range list {
		res[i] = dto.ToOrganizacionInvitacionDTO(&list[i])
	}
	return res, nil
}

func (uc *organizacionUseCase) ObtenerInvitacion(ctx context.Context, idInvitacion, idUsuario string) (*dto.OrganizacionInvitacionDTO, error) {
	inv, err := uc.repo.GetInvitacionByID(ctx, idInvitacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrgInvitacionNoEncontrada
		}
		return nil, err
	}

	if inv.IDUsuario != idUsuario {
		miembro, mErr := uc.repo.GetMiembro(ctx, inv.IDOrganizacion, idUsuario)
		if mErr != nil || (miembro.Rol != entity.OrgRolOwner && miembro.Rol != entity.OrgRolAdmin) {
			return nil, ErrOrgNoAutorizada
		}
	}

	res := dto.ToOrganizacionInvitacionDTO(inv)
	return &res, nil
}

func (uc *organizacionUseCase) ResponderInvitacion(ctx context.Context, idInvitacion, idUsuario string, aceptar bool) (*dto.OrganizacionInvitacionDTO, error) {
	inv, err := uc.repo.GetInvitacionByID(ctx, idInvitacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrgInvitacionNoEncontrada
		}
		return nil, err
	}
	if inv.IDUsuario != idUsuario {
		return nil, ErrOrgNoAutorizada
	}
	if inv.Estado != entity.OrgInvitacionPendiente {
		return nil, ErrOrgInvitacionYaResuelta
	}

	orgNombre := "la organización"
	if inv.Organizacion != nil && inv.Organizacion.Nombre != "" {
		orgNombre = inv.Organizacion.Nombre
	}

	if aceptar {
		if inv.Organizacion == nil || inv.Organizacion.Estado != entity.OrgEstadoAprobado {
			return nil, ErrOrgNoAprobada
		}
		miembro := &entity.OrganizacionMiembro{
			IDOrganizacion: inv.IDOrganizacion,
			IDUsuario:      idUsuario,
			Rol:            inv.Rol,
		}
		if err := uc.repo.AceptarInvitacionTx(ctx, inv, miembro); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrOrgInvitacionYaResuelta
			}
			return nil, err
		}

		if uc.notifUC != nil && inv.InvitadoPor != "" {
			rolLabel := "editor"
			if inv.Rol == entity.OrgRolAdmin {
				rolLabel = "administrador"
			}
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   inv.InvitadoPor,
				IDActor:     idUsuario,
				Tipo:        entity.NotifTipoOrganizacion,
				Mensaje:     fmt.Sprintf("aceptó tu invitación y ahora es %s de %s.", rolLabel, orgNombre),
				EntidadTipo: entity.NotifEntidadOrganizacion,
				IDEntidad:   inv.IDOrganizacion,
			})
		}
	} else {
		if err := uc.repo.UpdateInvitacionEstado(ctx, inv.IDInvitacion, entity.OrgInvitacionRechazada); err != nil {
			return nil, err
		}
		now := time.Now()
		inv.Estado = entity.OrgInvitacionRechazada
		inv.RespondidoEn = &now

		if uc.notifUC != nil && inv.InvitadoPor != "" {
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   inv.InvitadoPor,
				IDActor:     idUsuario,
				Tipo:        entity.NotifTipoOrganizacion,
				Mensaje:     fmt.Sprintf("rechazó tu invitación para unirse a %s.", orgNombre),
				EntidadTipo: entity.NotifEntidadOrganizacion,
				IDEntidad:   inv.IDOrganizacion,
			})
		}
	}

	res := dto.ToOrganizacionInvitacionDTO(inv)
	return &res, nil
}

func (uc *organizacionUseCase) ListarAdmin(ctx context.Context, estado string, page, limit int) (*dto.OrganizacionesPaginatedDTO, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	orgs, total, err := uc.repo.ListAdmin(ctx, estado, page, limit)
	if err != nil {
		return nil, err
	}
	data := make([]dto.OrganizacionDTO, len(orgs))
	for i := range orgs {
		data[i] = dto.ToOrganizacionDTO(&orgs[i])
	}
	return &dto.OrganizacionesPaginatedDTO{
		Data:  data,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (uc *organizacionUseCase) RevisarSolicitud(ctx context.Context, idOrganizacion, idModerador string, req dto.RevisarOrganizacionRequest) (*dto.OrganizacionDTO, error) {
	org, err := uc.repo.GetByID(ctx, idOrganizacion)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrgNoEncontrada
		}
		return nil, err
	}

	accion := strings.ToLower(strings.TrimSpace(req.Accion))
	now := time.Now()
	var notifMsg string

	switch accion {
	case "aprobar":
		org.Estado = entity.OrgEstadoAprobado
		org.Verificada = true
		org.MotivoRechazo = ""
		notifMsg = fmt.Sprintf("¡Tu organización %s fue aprobada como aliado verificado en Huellitas!", org.Nombre)
	case "rechazar":
		org.Estado = entity.OrgEstadoRechazado
		org.Verificada = false
		org.MotivoRechazo = strings.TrimSpace(req.MotivoRechazo)
		if org.MotivoRechazo != "" {
			notifMsg = fmt.Sprintf("Tu solicitud para %s no fue aprobada: %s", org.Nombre, org.MotivoRechazo)
		} else {
			notifMsg = fmt.Sprintf("Tu solicitud para %s no pudo ser aprobada en este momento.", org.Nombre)
		}
	case "suspender":
		org.Estado = entity.OrgEstadoSuspendido
		org.Verificada = false
		org.MotivoRechazo = strings.TrimSpace(req.MotivoRechazo)
		notifMsg = fmt.Sprintf("Tu página de aliado %s fue suspendida temporalmente por moderación.", org.Nombre)
	default:
		return nil, ErrOrgAccionInvalida
	}

	org.RevisadoPor = &idModerador
	org.RevisadoEn = &now

	if err := uc.repo.Update(ctx, org); err != nil {
		return nil, err
	}

	if uc.notifUC != nil && notifMsg != "" {
		_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
			IDUsuario:   org.IDUsuarioCreador,
			IDActor:     "",
			Tipo:        entity.NotifTipoOrganizacion,
			Mensaje:     notifMsg,
			EntidadTipo: entity.NotifEntidadOrganizacion,
			IDEntidad:   org.IDOrganizacion,
		})
	}

	res := dto.ToOrganizacionDTO(org)
	return &res, nil
}
