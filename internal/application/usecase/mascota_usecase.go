package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"

	"github.com/google/uuid"
)

type ReporteMascotaUseCase interface {
	Create(ctx context.Context, reporte *entity.ReporteMascota) error
	GetAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error)
	GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error)
	Update(ctx context.Context, reporte *entity.ReporteMascota, idUsuarioActual string, rolActual string) error
	Delete(ctx context.Context, id string, idUsuarioActual string, rolActual string, permanent bool) error
	DeleteBulk(ctx context.Context, ids []string, idUsuarioActual string, rolActual string, permanent bool) error
	GetStats(ctx context.Context) (*repository.ReportStats, error)
	GetDashboardStats(ctx context.Context) (*repository.AdminDashboardStats, error)
	GetRanking(ctx context.Context, metrica, periodo string, limit int) ([]repository.RankingReporteItem, error)
	RegistrarVista(ctx context.Context, id string) (int64, error)
	GetHistorial(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error)
	GetMapPoints(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, error)
	Compartir(ctx context.Context, idUsuario, idReporte string) error
	Descompartir(ctx context.Context, idUsuario, idReporte string) error
	GetCompartidosPorUsuario(ctx context.Context, idUsuario string) ([]entity.Compartir, error)
	MarcarReunido(ctx context.Context, idReporte, idUsuarioActual, rolActual string, datos repository.ReencuentroDatos) (*entity.ReporteMascota, error)
}

var ErrSinPermisoReunir = errors.New("no tienes permiso para marcar este reporte como reunido")

type FacebookPublisher interface {
	PublishReporte(ctx context.Context, reporte *entity.ReporteMascota) error
}

type IAIndexer interface {
	IndexarReporte(ctx context.Context, reporte *entity.ReporteMascota) error
}

type MediaCleaner interface {
	DeleteImagesByURLs(ctx context.Context, urls []string)
}

type reporteMascotaUseCase struct {
	repo           repository.ReporteMascotaRepository
	historialRepo  repository.HistorialReporteMascotaRepository
	usuarioRepo    repository.UsuarioRepository
	notifUC        NotificacionUseCase
	compartirRepo  repository.CompartirRepository
	fbPublisher    FacebookPublisher
	iaIndexer      IAIndexer
	mediaCleaner   MediaCleaner
	moderacionRepo repository.ModeracionRepository
}

func NewReporteMascotaUseCase(
	repo repository.ReporteMascotaRepository,
	historialRepo repository.HistorialReporteMascotaRepository,
	usuarioRepo repository.UsuarioRepository,
	notifUC NotificacionUseCase,
	compartirRepo repository.CompartirRepository,
	fbPublisher FacebookPublisher,
	iaIndexer IAIndexer,
	mediaCleaner MediaCleaner,
	moderacionRepo repository.ModeracionRepository,
) ReporteMascotaUseCase {
	return &reporteMascotaUseCase{
		repo:           repo,
		historialRepo:  historialRepo,
		usuarioRepo:    usuarioRepo,
		notifUC:        notifUC,
		compartirRepo:  compartirRepo,
		fbPublisher:    fbPublisher,
		iaIndexer:      iaIndexer,
		mediaCleaner:   mediaCleaner,
		moderacionRepo: moderacionRepo,
	}
}

// GeocodingResult representa los campos de ubicación estructurados obtenidos de Nominatim.
type GeocodingResult struct {
	Direccion    string
	Departamento string
	Provincia    string
	Distrito     string
}

var geocodingClient = &http.Client{Timeout: 5 * time.Second}

func geocodificarUbicacion(lat, lon float64) GeocodingResult {
	url := fmt.Sprintf("https://nominatim.openstreetmap.org/reverse?format=json&lat=%f&lon=%f&addressdetails=1", lat, lon)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "HuellitasApp/1.0")
	resp, err := geocodingClient.Do(req)
	if err != nil {
		return GeocodingResult{}
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return GeocodingResult{}
	}

	var result struct {
		DisplayName string `json:"display_name"`
		Address     struct {
			Suburb       string `json:"suburb"`
			CityDistrict string `json:"city_district"`
			Town         string `json:"town"`
			Village      string `json:"village"`
			Municipality string `json:"municipality"`
			City         string `json:"city"`
			County       string `json:"county"`
			State        string `json:"state"`
		} `json:"address"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return GeocodingResult{}
	}

	a := result.Address

	// Departamento: state
	depto := a.State

	// Provincia: county o city
	prov := a.County
	if prov == "" {
		prov = a.City
	}

	// Distrito: lo más específico disponible
	dist := a.Suburb
	if dist == "" {
		dist = a.CityDistrict
	}
	if dist == "" {
		dist = a.Town
	}
	if dist == "" {
		dist = a.Village
	}
	if dist == "" {
		dist = a.Municipality
	}
	if dist == "" {
		dist = a.City
	}

	return GeocodingResult{
		Direccion:    result.DisplayName,
		Departamento: depto,
		Provincia:    prov,
		Distrito:     dist,
	}
}

func (uc *reporteMascotaUseCase) Create(ctx context.Context, reporte *entity.ReporteMascota) error {
	// Verificar si el usuario está verificado (solo se restringe al rol de cliente 'user')
	usuario, err := uc.usuarioRepo.GetForAuth(ctx, reporte.IDUsuario)
	if err == nil && usuario != nil {
		if usuario.Role != nil && usuario.Role.Slug == "user" && !usuario.IsVerificado {
			return fmt.Errorf("debes verificar tu cuenta antes de poder crear un reporte")
		}
	}

	// Validación obligatoria: Al menos una imagen
	if len(reporte.Imagenes) == 0 {
		return fmt.Errorf("el reporte debe contener al menos una imagen para ser publicado")
	}

	if reporte.IDReporteMascota == "" {
		reporte.IDReporteMascota = uuid.New().String()
	}

	if reporte.Ubicacion != nil {
		// Si falta alguno de los datos de dirección estructurada, los resolvemos automáticamente
		if reporte.Direccion == "" || reporte.Departamento == "" || reporte.Provincia == "" || reporte.Distrito == "" {
			geo := geocodificarUbicacion(reporte.Ubicacion.Lat, reporte.Ubicacion.Lng)
			if reporte.Direccion == "" {
				reporte.Direccion = geo.Direccion
			}
			if reporte.Departamento == "" {
				reporte.Departamento = geo.Departamento
			}
			if reporte.Provincia == "" {
				reporte.Provincia = geo.Provincia
			}
			if reporte.Distrito == "" {
				reporte.Distrito = geo.Distrito
			}
		}
	}

	for i := range reporte.Imagenes {
		imgID := uuid.New().String()
		reporte.Imagenes[i].IDImagenMascota = imgID
		reporte.Imagenes[i].IDReporteMascota = reporte.IDReporteMascota
	}

	if err := uc.repo.Create(ctx, reporte); err != nil {
		return err
	}

	// Disparar notificaciones en segundo plano
	if reporte.Ubicacion != nil {
		go uc.notificarUsuariosCercanos(reporte)
	}

	// --- Menciones ---
	if reporte.Descripcion != "" {
		go uc.notificarMenciones(ctx, reporte.IDUsuario, reporte.Descripcion, "REPORTE", reporte.IDReporteMascota)
	}

	// --- Publicación automática en página de Facebook ---
	if uc.fbPublisher != nil && !reporte.EstaArchivado {
		reporteCopia := *reporte
		go uc.publicarEnFacebook(&reporteCopia)
	}

	// --- Indexación vectorial automática en HuellitasIA (pgvector) ---
	if uc.iaIndexer != nil && len(reporte.Imagenes) > 0 {
		reporteCopia := *reporte
		reporteCopia.Imagenes = append([]entity.ImagenMascota(nil), reporte.Imagenes...)
		go uc.indexarEnIA(&reporteCopia)
	}

	return nil
}

func (uc *reporteMascotaUseCase) indexarEnIA(reporte *entity.ReporteMascota) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_ = uc.iaIndexer.IndexarReporte(ctx, reporte)
}

func (uc *reporteMascotaUseCase) publicarEnFacebook(reporte *entity.ReporteMascota) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	_ = uc.fbPublisher.PublishReporte(ctx, reporte)
}

func (uc *reporteMascotaUseCase) notificarMenciones(_ context.Context, idActor, contenido, entidadTipo, idEntidad string) {
	nombres := ExtraerMenciones(contenido)
	if len(nombres) == 0 {
		return
	}

	// Crear contexto propio para evitar cancelaciones del request principal
	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usuarios, err := uc.usuarioRepo.GetByNames(bgCtx, nombres)
	if err != nil {
		return
	}

	destinatarios := make([]DestinatarioNotificacion, 0, len(usuarios))
	for _, u := range usuarios {
		if u.IDUsuario == idActor {
			continue
		}
		prefs := u.PreferenciasNotificacion
		destinatarios = append(destinatarios, DestinatarioNotificacion{
			IDUsuario:    u.IDUsuario,
			FCMToken:     u.FCMToken,
			Preferencias: &prefs,
		})
	}
	if len(destinatarios) > 0 {
		_ = uc.notifUC.CrearNotificacionesEnLote(bgCtx, CrearNotificacionesLoteInput{
			Destinatarios: destinatarios,
			IDActor:       idActor,
			Tipo:          entity.NotifTipoMencion,
			Mensaje:       "te mencionó en un reporte",
			EntidadTipo:   entidadTipo,
			IDEntidad:     idEntidad,
		})
	}
}


func (uc *reporteMascotaUseCase) notificarUsuariosCercanos(reporte *entity.ReporteMascota) {
	// No emitir alertas cercanas para reportes archivados o ya reunidos (estado 4)
	if reporte == nil || reporte.Ubicacion == nil || reporte.EstaArchivado || reporte.Estado == 4 {
		return
	}

	// Crear un contexto independiente para la tarea en segundo plano
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Obtener nombre del autor para personalizar el mensaje
	autor, err := uc.usuarioRepo.GetBasicByID(ctx, reporte.IDUsuario)
	if err != nil {
		fmt.Printf("ERROR: no se pudo obtener el autor del reporte: %v\n", err)
		return
	}

	// 2. Buscar usuarios cuya cobertura cubre el punto y cuyas preferencias coinciden con estado y especie
	estado := reporte.Estado
	usuarios, err := uc.usuarioRepo.FindUsersByAreaOfInterest(ctx, reporte.Ubicacion.Lat, reporte.Ubicacion.Lng, reporte.IDUsuario, &estado, reporte.IDEspecie)
	if err != nil {
		fmt.Printf("ERROR: falló búsqueda de usuarios cercanos: %v\n", err)
		return
	}

	// 3. Construir mensaje personalizado con contexto del estado del reporte
	nombreMascota := reporte.Nombre
	if nombreMascota == "" {
		nombreMascota = "una mascota"
	}
	etiquetaEstado := "un reporte de"
	switch reporte.Estado {
	case 1:
		etiquetaEstado = "una mascota encontrada:"
	case 2:
		etiquetaEstado = "una mascota perdida:"
	case 3:
		etiquetaEstado = "un avistamiento de"
	case 5:
		etiquetaEstado = "una mascota en adopción:"
	}
	mensaje := fmt.Sprintf("%s reportó %s %s cerca de tu zona 🐾", autor.Nombre, etiquetaEstado, nombreMascota)

	// 4. Enviar notificaciones en lote (1 batch SQL + 1 multicast FCM en bloques de 500)
	destinatarios := make([]DestinatarioNotificacion, 0, len(usuarios))
	for _, u := range usuarios {
		if u.IDUsuario == reporte.IDUsuario {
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

	if err := uc.notifUC.CrearNotificacionesEnLote(ctx, CrearNotificacionesLoteInput{
		Destinatarios: destinatarios,
		IDActor:       reporte.IDUsuario,
		Tipo:          entity.NotifTipoReporteCercano,
		Mensaje:       mensaje,
		EntidadTipo:   entity.NotifEntidadReporte,
		IDEntidad:     reporte.IDReporteMascota,
	}); err != nil {
		fmt.Printf("ERROR: no se pudieron notificar los usuarios cercanos: %v\n", err)
	}
}

func (uc *reporteMascotaUseCase) GetAll(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, int64, error) {
	return uc.repo.FindAll(ctx, filtros)
}

func (uc *reporteMascotaUseCase) GetByID(ctx context.Context, id string) (*entity.ReporteMascota, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *reporteMascotaUseCase) Update(ctx context.Context, reporte *entity.ReporteMascota, idUsuarioActual string, rolActual string) error {
	// 1. Obtener el reporte anterior
	viejoReporte, err := uc.repo.FindByID(ctx, reporte.IDReporteMascota)
	if err != nil {
		return err
	}

	// 2. Verificar permisos: Dueño, Staff o permiso explícito "reportes:editar"
	tienePermiso := rolActual == "admin" || rolActual == "moderator" || viejoReporte.IDUsuario == idUsuarioActual
	if !tienePermiso && uc.usuarioRepo != nil {
		if usuario, uErr := uc.usuarioRepo.GetForAuth(ctx, idUsuarioActual); uErr == nil && usuario != nil {
			tienePermiso = usuario.HasPermission("reportes", "editar")
		}
	}
	if !tienePermiso {
		return fmt.Errorf("no tienes permiso para editar este reporte")
	}

	// 2b. Validación obligatoria: No se puede dejar el reporte sin imágenes
	if len(reporte.Imagenes) == 0 {
		return fmt.Errorf("el reporte no puede quedar sin imágenes. Por favor, sube al menos una")
	}

	// 3. Preservar el usuario original (solo staff puede reasignar el propietario de un reporte)
	esStaff := rolActual == "admin" || rolActual == "moderator" || rolActual == "moderador"
	if !esStaff || reporte.IDUsuario == "" {
		reporte.IDUsuario = viejoReporte.IDUsuario
	}

	// 4. Actualizar ubicación si es necesario
	if reporte.Ubicacion != nil {
		if reporte.Direccion == "" || reporte.Departamento == "" || reporte.Provincia == "" || reporte.Distrito == "" {
			geo := geocodificarUbicacion(reporte.Ubicacion.Lat, reporte.Ubicacion.Lng)
			if reporte.Direccion == "" {
				reporte.Direccion = geo.Direccion
			}
			if reporte.Departamento == "" {
				reporte.Departamento = geo.Departamento
			}
			if reporte.Provincia == "" {
				reporte.Provincia = geo.Provincia
			}
			if reporte.Distrito == "" {
				reporte.Distrito = geo.Distrito
			}
		}
	}

	for i := range reporte.Imagenes {
		imgID := uuid.New().String()
		reporte.Imagenes[i].IDImagenMascota = imgID
		reporte.Imagenes[i].IDReporteMascota = reporte.IDReporteMascota
	}

	// 5. Guardar el reporte actualizado
	if err := uc.repo.Update(ctx, reporte); err != nil {
		return err
	}

	// 5b. Limpiar en Cloudinary las imágenes eliminadas o reemplazadas del reporte
	if uc.mediaCleaner != nil && len(viejoReporte.Imagenes) > 0 {
		nuevasURLs := make(map[string]struct{}, len(reporte.Imagenes))
		for _, img := range reporte.Imagenes {
			if img.URL != "" {
				nuevasURLs[img.URL] = struct{}{}
			}
		}
		var obsoletas []string
		for _, oldImg := range viejoReporte.Imagenes {
			if oldImg.URL == "" {
				continue
			}
			if _, sigue := nuevasURLs[oldImg.URL]; !sigue {
				obsoletas = append(obsoletas, oldImg.URL)
			}
		}
		if len(obsoletas) > 0 {
			go uc.mediaCleaner.DeleteImagesByURLs(context.Background(), obsoletas)
		}
	}

	// 6. Registrar cambios en historial
	uc.registrarCambios(ctx, viejoReporte, reporte, idUsuarioActual)

	// 7. Notificar menciones si la descripción cambió
	if reporte.Descripcion != "" && reporte.Descripcion != viejoReporte.Descripcion {
		go uc.notificarMenciones(ctx, idUsuarioActual, reporte.Descripcion, "REPORTE", reporte.IDReporteMascota)
	}

	// 8. Re-indexar imágenes del reporte actualizado en HuellitasIA (pgvector)
	if uc.iaIndexer != nil && len(reporte.Imagenes) > 0 {
		reporteCopia := *reporte
		reporteCopia.Imagenes = append([]entity.ImagenMascota(nil), reporte.Imagenes...)
		go uc.indexarEnIA(&reporteCopia)
	}

	return nil
}

// registrarCambios guarda un snapshot completo y solo los cambios en JSONB
func (uc *reporteMascotaUseCase) registrarCambios(ctx context.Context, viejo, nuevo *entity.ReporteMascota, idUsuario string) {
	// Detectar qué cambió
	cambios := map[string]map[string]interface{}{}

	campos := []struct {
		nombre string
		viejo  interface{}
		nuevo  interface{}
	}{
		{"nombre", viejo.Nombre, nuevo.Nombre},
		{"id_especie", viejo.IDEspecie, nuevo.IDEspecie},
		{"id_raza", viejo.IDRaza, nuevo.IDRaza},
		{"caracteristicas", string(viejo.Caracteristicas), string(nuevo.Caracteristicas)},
		{"descripcion", viejo.Descripcion, nuevo.Descripcion},
		{"estado", viejo.Estado, nuevo.Estado},
		{"direccion", viejo.Direccion, nuevo.Direccion},
		{"radio", viejo.Radio, nuevo.Radio},
		{"fecha_avistamiento", viejo.FechaAvistamiento, nuevo.FechaAvistamiento},
		{"hora_avistamiento", viejo.HoraAvistamiento, nuevo.HoraAvistamiento},
		{"departamento", viejo.Departamento, nuevo.Departamento},
		{"provincia", viejo.Provincia, nuevo.Provincia},
		{"distrito", viejo.Distrito, nuevo.Distrito},
		{"esta_archivado", viejo.EstaArchivado, nuevo.EstaArchivado},
	}

	// Solo agregar cambios reales
	for _, c := range campos {
		if c.viejo != c.nuevo {
			cambios[c.nombre] = map[string]interface{}{
				"anterior": c.viejo,
				"nuevo":    c.nuevo,
			}
		}
	}

	// Si no hay cambios, no registrar
	if len(cambios) == 0 {
		return
	}

	// Serializar snapshot (TODO el reporte)
	snapshotJSON, _ := json.Marshal(nuevo)

	// Serializar cambios (SOLO lo modificado)
	cambiosJSON, _ := json.Marshal(cambios)

	// Crear registro de historial
	historial := &entity.HistorialReporteMascota{
		IDHistorialReporte: uuid.New().String(),
		IDReporteMascota:   nuevo.IDReporteMascota,
		Snapshot:           json.RawMessage(snapshotJSON),
		Cambios:            json.RawMessage(cambiosJSON),
		IDUsuario:          idUsuario,
		ModificadoEn:       time.Now(),
	}

	// Guardar (ignorar errores de historial)
	_ = uc.historialRepo.Create(ctx, historial)
}

func (uc *reporteMascotaUseCase) Delete(ctx context.Context, id string, idUsuarioActual string, rolActual string, permanent bool) error {
	var reporte *entity.ReporteMascota
	var err error
	if permanent {
		reporte, err = uc.repo.FindByID(ctx, id)
	} else {
		reporte, err = uc.repo.FindBasicByID(ctx, id)
	}
	if err != nil {
		return err
	}

	// Verificar permisos: Dueño, Staff o permiso explícito "reportes:eliminar"
	tienePermiso := rolActual == "admin" || rolActual == "moderator" || reporte.IDUsuario == idUsuarioActual
	if !tienePermiso && uc.usuarioRepo != nil {
		if usuario, uErr := uc.usuarioRepo.GetForAuth(ctx, idUsuarioActual); uErr == nil && usuario != nil {
			tienePermiso = usuario.HasPermission("reportes", "eliminar")
		}
	}
	if !tienePermiso {
		return fmt.Errorf("no tienes permiso para eliminar este reporte")
	}

	if permanent {
		urls, _ := uc.repo.GetImageURLsByReportIDs(ctx, []string{id})
		if err := uc.repo.HardDelete(ctx, id); err != nil {
			return err
		}
		if uc.mediaCleaner != nil && len(urls) > 0 {
			go uc.mediaCleaner.DeleteImagesByURLs(context.Background(), urls)
		}
	} else if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}

	if reporte.IDUsuario != idUsuarioActual && uc.moderacionRepo != nil {
		_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
			IDModeracion:       uuid.New().String(),
			IDUsuarioModerador: idUsuarioActual,
			Accion:             entity.AccionEliminarPublicacion,
			TipoObjetivo:       entity.ObjetivoReporte,
			IDObjetivo:         id,
			Razon:              "Eliminación directa por moderación",
		})
	}
	return nil
}

func (uc *reporteMascotaUseCase) DeleteBulk(ctx context.Context, ids []string, idUsuarioActual string, rolActual string, permanent bool) error {
	hasGlobalDelete := rolActual == "admin" || rolActual == "moderator"
	if !hasGlobalDelete && uc.usuarioRepo != nil {
		if usuario, uErr := uc.usuarioRepo.GetForAuth(ctx, idUsuarioActual); uErr == nil && usuario != nil {
			hasGlobalDelete = usuario.HasPermission("reportes", "eliminar")
		}
	}

	// Recopilar IDs ajenos para registrar en auditoría si los borra un moderador (consulta mínima sin preloads)
	var moderatedIDs []string
	for _, id := range ids {
		var reporte *entity.ReporteMascota
		var err error
		if permanent {
			reporte, err = uc.repo.FindByID(ctx, id)
		} else {
			reporte, err = uc.repo.FindBasicByID(ctx, id)
		}
		if err != nil {
			continue
		}
		if reporte.IDUsuario != idUsuarioActual {
			if !hasGlobalDelete {
				return fmt.Errorf("no tienes permiso para eliminar uno de los reportes seleccionados")
			}
			moderatedIDs = append(moderatedIDs, id)
		}
	}

	if permanent {
		urls, _ := uc.repo.GetImageURLsByReportIDs(ctx, ids)
		if err := uc.repo.HardDeleteBulk(ctx, ids); err != nil {
			return err
		}
		if uc.mediaCleaner != nil && len(urls) > 0 {
			go uc.mediaCleaner.DeleteImagesByURLs(context.Background(), urls)
		}
	} else if err := uc.repo.DeleteBulk(ctx, ids); err != nil {
		return err
	}

	if uc.moderacionRepo != nil {
		for _, id := range moderatedIDs {
			_ = uc.moderacionRepo.Create(ctx, &entity.RegistroModeracion{
				IDModeracion:       uuid.New().String(),
				IDUsuarioModerador: idUsuarioActual,
				Accion:             entity.AccionEliminarPublicacion,
				TipoObjetivo:       entity.ObjetivoReporte,
				IDObjetivo:         id,
				Razon:              "Eliminación masiva por moderación",
			})
		}
	}
	return nil
}

func (uc *reporteMascotaUseCase) GetStats(ctx context.Context) (*repository.ReportStats, error) {
	return uc.repo.GetStats(ctx)
}

func (uc *reporteMascotaUseCase) GetDashboardStats(ctx context.Context) (*repository.AdminDashboardStats, error) {
	return uc.repo.GetDashboardStats(ctx)
}

func (uc *reporteMascotaUseCase) GetHistorial(ctx context.Context, idReporte string, limit, offset int) ([]entity.HistorialReporteMascota, int64, error) {
	return uc.historialRepo.GetByReporteID(ctx, idReporte, limit, offset)
}
func (uc *reporteMascotaUseCase) GetMapPoints(ctx context.Context, filtros repository.ReporteFiltros) ([]entity.ReporteMascota, error) {
	return uc.repo.GetMapPoints(ctx, filtros)
}

func (uc *reporteMascotaUseCase) Compartir(ctx context.Context, idUsuario, idReporte string) error {
	// Verificar que el reporte existe
	reporte, err := uc.repo.FindByID(ctx, idReporte)
	if err != nil {
		return fmt.Errorf("el reporte no existe")
	}

	if err := uc.compartirRepo.Compartir(ctx, idUsuario, idReporte); err != nil {
		return err
	}

	// Notificar al dueño (o a la organización) del reporte original si no es el mismo que comparte
	targetOrgID := ""
	if reporte.IDOrganizacion != nil {
		targetOrgID = *reporte.IDOrganizacion
	}
	if targetOrgID != "" || reporte.IDUsuario != idUsuario {
		actor, err := uc.usuarioRepo.GetBasicByID(ctx, idUsuario)
		if err == nil && actor != nil {
			nombreMascota := "su publicación"
			if reporte.Nombre != "" {
				nombreMascota = fmt.Sprintf("a %s", reporte.Nombre)
			}
			mensaje := fmt.Sprintf("%s compartió %s 🐾", actor.Nombre, nombreMascota)

			go func() {
				bgCtx := context.Background()
				_ = uc.notifUC.CrearNotificacion(bgCtx, CrearNotificacionInput{
					IDUsuario:      reporte.IDUsuario,
					IDOrganizacion: targetOrgID,
					IDActor:        idUsuario,
					Tipo:           "COMPARTIDO",
					Mensaje:        mensaje,
					EntidadTipo:    "REPORTE",
					IDEntidad:      idReporte,
				})
			}()
		}
	}

	return nil
}

func (uc *reporteMascotaUseCase) Descompartir(ctx context.Context, idUsuario, idReporte string) error {
	return uc.compartirRepo.Descompartir(ctx, idUsuario, idReporte)
}

func (uc *reporteMascotaUseCase) GetCompartidosPorUsuario(ctx context.Context, idUsuario string) ([]entity.Compartir, error) {
	return uc.compartirRepo.CompartidosPorUsuario(ctx, idUsuario)
}

func (uc *reporteMascotaUseCase) GetRanking(ctx context.Context, metrica, periodo string, limit int) ([]repository.RankingReporteItem, error) {
	return uc.repo.GetRanking(ctx, metrica, periodo, limit)
}

func (uc *reporteMascotaUseCase) RegistrarVista(ctx context.Context, id string) (int64, error) {
	return uc.repo.RegistrarVista(ctx, id)
}

func (uc *reporteMascotaUseCase) MarcarReunido(ctx context.Context, idReporte, idUsuarioActual, rolActual string, datos repository.ReencuentroDatos) (*entity.ReporteMascota, error) {
	reporte, err := uc.repo.FindBasicByID(ctx, idReporte)
	if err != nil || reporte == nil {
		return nil, ErrReporteNoEncontrado
	}

	esStaff := isStaffRol(rolActual)
	if !esStaff && !strings.EqualFold(strings.TrimSpace(reporte.IDUsuario), strings.TrimSpace(idUsuarioActual)) {
		return nil, ErrSinPermisoReunir
	}

	datos.HistoriaReencuentro = strings.TrimSpace(datos.HistoriaReencuentro)
	datos.FotoReencuentro = strings.TrimSpace(datos.FotoReencuentro)

	if err := uc.repo.MarcarReunido(ctx, idReporte, datos); err != nil {
		return nil, err
	}

	// Si hubo un usuario de la comunidad que ayudó en el reencuentro, enviar notificación de agradecimiento
	if uc.notifUC != nil && datos.IDUsuarioAyudante != nil {
		idAyudante := strings.TrimSpace(*datos.IDUsuarioAyudante)
		if idAyudante != "" && !strings.EqualFold(idAyudante, reporte.IDUsuario) {
			nombreMascota := "la mascota"
			if full, err := uc.repo.FindByID(ctx, idReporte); err == nil && full != nil {
				if strings.TrimSpace(full.Nombre) != "" {
					nombreMascota = strings.TrimSpace(full.Nombre)
				}
				_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
					IDUsuario:   idAyudante,
					IDActor:     idUsuarioActual,
					Tipo:        entity.NotifTipoAvistamiento,
					Mensaje:     fmt.Sprintf("¡Gracias a tu ayuda, %s se reunió con su familia! 🎉", nombreMascota),
					EntidadTipo: entity.NotifEntidadReporte,
					IDEntidad:   idReporte,
				})
				return full, nil
			}
			_ = uc.notifUC.CrearNotificacion(ctx, CrearNotificacionInput{
				IDUsuario:   idAyudante,
				IDActor:     idUsuarioActual,
				Tipo:        entity.NotifTipoAvistamiento,
				Mensaje:     fmt.Sprintf("¡Gracias a tu ayuda, %s se reunió con su familia! 🎉", nombreMascota),
				EntidadTipo: entity.NotifEntidadReporte,
				IDEntidad:   idReporte,
			})
		}
	}

	updated, err := uc.repo.FindByID(ctx, idReporte)
	if err != nil {
		return reporte, nil
	}
	return updated, nil
}
