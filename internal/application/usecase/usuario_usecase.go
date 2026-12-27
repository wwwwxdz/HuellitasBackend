package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"mascotas/internal/infrastructure/service"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UsuarioUseCase interface {
	Register(ctx context.Context, usuario *entity.Usuario) error
	GetByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetBasicByID(ctx context.Context, id string) (*entity.Usuario, error)
	GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error)
	GetStats(ctx context.Context) (repository.UsuarioStats, error)
	Update(ctx context.Context, usuario *entity.Usuario) error
	UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error
	UpdatePassword(ctx context.Context, id string, newPass string) error
	UpdateFCMToken(ctx context.Context, id string, token string) error
	GetPreferenciasNotificacion(ctx context.Context, id string) (entity.PreferenciasNotificacion, error)
	UpdatePreferenciasNotificacion(ctx context.Context, id string, req dto.UpdatePreferenciasNotificacionRequest) (entity.PreferenciasNotificacion, error)
	RequestRecoveryCode(ctx context.Context, identifier string) (string, error)
	RequestRegistrationCode(ctx context.Context, email string) (string, error)
	ResetPasswordWithCode(ctx context.Context, identifier, code, newPass string) error
	RegisterWithCode(ctx context.Context, email, code, nombre, password string) (*entity.Usuario, error)
	SearchMentions(ctx context.Context, query string) ([]entity.Usuario, error)
	GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error)
	Delete(ctx context.Context, id string) error
	GetActividad(ctx context.Context, idUsuario string, page, limit int, tipo string) (*dto.UsuarioActividadResponse, error)
	RegistrarEventoModeracion(ctx context.Context, idModerador, accion, tipoObjetivo, idObjetivo, razon string) error
}

type usuarioUseCase struct {
	repo               repository.UsuarioRepository
	roleRepo           repository.RoleRepository
	codigoRegistroRepo repository.CodigoRegistroRepository
	emailService       service.EmailService
	mediaCleaner       MediaCleaner
}

func NewUsuarioUseCase(
	repo repository.UsuarioRepository,
	roleRepo repository.RoleRepository,
	codigoRegistroRepo repository.CodigoRegistroRepository,
	emailService service.EmailService,
	mediaCleaner MediaCleaner,
) UsuarioUseCase {
	return &usuarioUseCase{
		repo:               repo,
		roleRepo:           roleRepo,
		codigoRegistroRepo: codigoRegistroRepo,
		emailService:       emailService,
		mediaCleaner:       mediaCleaner,
	}
}

func (uc *usuarioUseCase) Register(ctx context.Context, usuario *entity.Usuario) error {
	// Respetar UUID provisto o generar uno nuevo
	if usuario.IDUsuario == "" {
		usuario.IDUsuario = uuid.New().String()
	}

	// Setear valores por defecto si no vienen especificados
	if usuario.IDRol == "" {
		usuario.IDRol = uc.getDefaultUserRoleID(ctx)
	}
	// Activo por defecto es true en la entidad GORM, pero aquí aseguramos si es necesario.
	// Si queremos que sea true por defecto solo si no se especificó, podemos chequear
	// pero como Activo es bool, false es el valor cero.
	// En este caso, el Handler ya se encarga de pasar el valor del DTO.
	// Solo seteamos CreadoEn y ActualizadoEn que son responsabilidad del sistema.
	usuario.CreadoEn = time.Now()
	usuario.ActualizadoEn = time.Now()

	// Hashear contraseña
	hashed, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}
	usuario.Password = string(hashed)

	return uc.repo.Create(ctx, usuario)
}

func (uc *usuarioUseCase) GetByID(ctx context.Context, id string) (*entity.Usuario, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *usuarioUseCase) GetBasicByID(ctx context.Context, id string) (*entity.Usuario, error) {
	return uc.repo.GetBasicByID(ctx, id)
}

func (uc *usuarioUseCase) GetAll(ctx context.Context, limit, offset int, filters repository.UsuarioFilters) ([]entity.Usuario, int64, error) {
	return uc.repo.GetAll(ctx, limit, offset, filters)
}

func (uc *usuarioUseCase) GetStats(ctx context.Context) (repository.UsuarioStats, error) {
	return uc.repo.GetStats(ctx)
}


func (uc *usuarioUseCase) Update(ctx context.Context, usuario *entity.Usuario) error {
	usuario.ActualizadoEn = time.Now()

	// Verificar regla de cambio de nombre (1 vez al mes)
	dbUser, err := uc.repo.GetBasicByID(ctx, usuario.IDUsuario)
	if err == nil {
		if dbUser.Nombre != usuario.Nombre {
			if dbUser.UltimoCambioNombre != nil {
				limite := dbUser.UltimoCambioNombre.Add(30 * 24 * time.Hour)
				if time.Now().Before(limite) {
					restante := time.Until(limite)
					dias := int(restante.Hours()/24) + 1
					return fmt.Errorf("solo puedes cambiar tu nombre una vez al mes. Inténtalo de nuevo en %d días", dias)
				}
			}
			now := time.Now()
			usuario.UltimoCambioNombre = &now
		} else {
			usuario.UltimoCambioNombre = dbUser.UltimoCambioNombre
		}
	}

	// Solo hashear si viene una nueva contraseña
	if usuario.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("error procesando contraseña")
		}
		usuario.Password = string(hashed)
	}

	if err := uc.repo.Update(ctx, usuario); err != nil {
		return err
	}

	// Eliminar de Cloudinary la foto de perfil/portada anterior si fue reemplazada o quitada
	if uc.mediaCleaner != nil && dbUser != nil {
		var urlsToDelete []string
		if dbUser.FotoPerfil != "" && dbUser.FotoPerfil != usuario.FotoPerfil {
			urlsToDelete = append(urlsToDelete, dbUser.FotoPerfil)
		}
		if dbUser.FotoPortada != "" && dbUser.FotoPortada != usuario.FotoPortada {
			urlsToDelete = append(urlsToDelete, dbUser.FotoPortada)
		}
		if len(urlsToDelete) > 0 {
			go uc.mediaCleaner.DeleteImagesByURLs(context.Background(), urlsToDelete)
		}
	}

	return nil
}

func (uc *usuarioUseCase) UpdatePermisos(ctx context.Context, id string, permisos entity.PermisoList) error {
	return uc.repo.UpdatePermisos(ctx, id, permisos)
}

func (uc *usuarioUseCase) UpdatePassword(ctx context.Context, id string, newPass string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}
	return uc.repo.UpdatePassword(ctx, id, string(hashed))
}

func (uc *usuarioUseCase) UpdateFCMToken(ctx context.Context, id string, token string) error {
	return uc.repo.UpdateFCMToken(ctx, id, token)
}

func (uc *usuarioUseCase) GetPreferenciasNotificacion(ctx context.Context, id string) (entity.PreferenciasNotificacion, error) {
	usuario, err := uc.repo.GetBasicByID(ctx, id)
	if err != nil {
		return entity.DefaultPreferenciasNotificacion(), err
	}
	prefs := usuario.PreferenciasNotificacion
	prefs.Normalize()
	return prefs, nil
}

func (uc *usuarioUseCase) UpdatePreferenciasNotificacion(ctx context.Context, id string, req dto.UpdatePreferenciasNotificacionRequest) (entity.PreferenciasNotificacion, error) {
	usuario, err := uc.repo.GetBasicByID(ctx, id)
	if err != nil {
		return entity.DefaultPreferenciasNotificacion(), err
	}

	prefs := usuario.PreferenciasNotificacion
	if req.AlertasCercanas != nil {
		prefs.AlertasCercanas = *req.AlertasCercanas
	}
	if req.Avistamientos != nil {
		prefs.Avistamientos = *req.Avistamientos
	}
	if req.Mensajes != nil {
		prefs.Mensajes = *req.Mensajes
	}
	if req.Menciones != nil {
		prefs.Menciones = *req.Menciones
	}
	if req.Comentarios != nil {
		prefs.Comentarios = *req.Comentarios
	}
	if req.Likes != nil {
		prefs.Likes = *req.Likes
	}
	if req.EstadosReporte != nil {
		prefs.EstadosReporte = *req.EstadosReporte
	}
	if req.EspeciesIDs != nil {
		prefs.EspeciesIDs = *req.EspeciesIDs
	}

	prefs.Normalize()
	if err := uc.repo.UpdatePreferenciasNotificacion(ctx, id, prefs); err != nil {
		return prefs, err
	}
	return prefs, nil
}

func (uc *usuarioUseCase) RequestRecoveryCode(ctx context.Context, identifier string) (string, error) {
	// Buscar por email o teléfono
	user, err := uc.repo.GetByEmail(ctx, identifier)
	if err != nil {
		user, err = uc.repo.GetByTelefono(ctx, identifier)
		if err != nil {
			return "", errors.New("usuario no encontrado")
		}
	}

	// Generar código de 6 dígitos
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	code := fmt.Sprintf("%06d", (uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2]))%1000000)

	// Guardar en DB
	expires := time.Now().Add(10 * time.Minute)
	user.RecoveryCode = code
	user.RecoveryExpires = &expires

	if err := uc.repo.Update(ctx, user); err != nil {
		return "", err
	}

	// Enviar por email (si tiene) o loguear para el caso de teléfono
	if err := uc.emailService.SendRecoveryCode(user.Email, code); err != nil {
		// Silenciar el error en produccion/pruebas para no impedir el flujo si Resend no esta configurado con dominio
		fmt.Printf("[RESEND_ERROR_IGNORED] Error enviando correo de recuperacion a %s: %v. Codigo generado: %s\n", user.Email, err, code)
	}
	return code, nil
}

func (uc *usuarioUseCase) RequestRegistrationCode(ctx context.Context, email string) (string, error) {
	// 1. Verificar si ya existe un usuario REAL y verificado
	user, err := uc.repo.GetByEmail(ctx, email)
	if err == nil && user.Password != "" {
		return "", errors.New("este correo ya está registrado")
	}

	// 2. Generar código de 6 dígitos
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	code := fmt.Sprintf("%06d", (uint32(b[0])<<16|uint32(b[1])<<8|uint32(b[2]))%1000000)

	expires := time.Now().Add(10 * time.Minute)

	// 3. Guardar el código temporal en la tabla de códigos de registro (Upsert)
	codReg := &entity.CodigoRegistro{
		Email:    email,
		Codigo:   code,
		ExpiraEn: expires,
		CreadoEn: time.Now(),
	}
	if err := uc.codigoRegistroRepo.Save(ctx, codReg); err != nil {
		return "", err
	}

	// 4. Enviar el correo
	if err := uc.emailService.SendRegistrationCode(email, code); err != nil {
		// Silenciar el error en produccion/pruebas para no impedir el flujo si Resend no esta configurado con dominio
		fmt.Printf("[RESEND_ERROR_IGNORED] Error enviando correo de registro a %s: %v. Codigo generado: %s\n", email, err, code)
	}
	return code, nil
}

func (uc *usuarioUseCase) RegisterWithCode(ctx context.Context, email, code, nombre, password string) (*entity.Usuario, error) {
	// 1. Verificar si ya está registrado (con password)
	existUser, err := uc.repo.GetByEmail(ctx, email)
	if err == nil && existUser.Password != "" {
		return nil, errors.New("este correo ya está registrado")
	}

	// 2. Obtener el código temporal
	codReg, err := uc.codigoRegistroRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("código de registro no solicitado o expirado")
	}

	// 3. Validar código
	if codReg.Codigo != code {
		return nil, errors.New("código de verificación inválido")
	}

	// 4. Validar expiración
	if time.Now().After(codReg.ExpiraEn) {
		return nil, errors.New("el código ha expirado")
	}

	// 5. Hashear contraseña del nuevo usuario
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("error procesando contraseña")
	}

	// 6. Obtener rol por defecto para usuarios registrados por la app ("user")
	idRol := uc.getDefaultUserRoleID(ctx)

	// 7. Crear el usuario final directamente en la tabla usuarios (100% verificado)
	nuevoUsuario := &entity.Usuario{
		IDUsuario:     uuid.New().String(),
		Email:         email,
		Nombre:        nombre,
		Telefono:      "",
		Ciudad:        "",
		Departamento:  "",
		Provincia:     "",
		Distrito:      "",
		Password:      string(hashed),
		IDRol:         idRol,
		CreadoEn:      time.Now(),
		ActualizadoEn: time.Now(),
	}

	// Si existía un usuario anterior incompleto de otros flujos (sin password), lo eliminamos primero
	if existUser != nil {
		_ = uc.repo.Delete(ctx, existUser.IDUsuario)
	}

	if err := uc.repo.Create(ctx, nuevoUsuario); err != nil {
		return nil, err
	}

	// 8. Eliminar el código temporal usado de la base de datos
	_ = uc.codigoRegistroRepo.Delete(ctx, email)

	return nuevoUsuario, nil
}

func (uc *usuarioUseCase) ResetPasswordWithCode(ctx context.Context, identifier, code, newPass string) error {
	user, err := uc.repo.GetByEmail(ctx, identifier)
	if err != nil {
		user, err = uc.repo.GetByTelefono(ctx, identifier)
		if err != nil {
			return errors.New("código de recuperación inválido o expirado")
		}
	}

	if user.RecoveryCode == "" || user.RecoveryCode != code {
		return errors.New("código de recuperación inválido o expirado")
	}

	if user.RecoveryExpires == nil || time.Now().After(*user.RecoveryExpires) {
		return errors.New("código de recuperación inválido o expirado")
	}

	// Hashear nueva contraseña
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando contraseña")
	}

	// Limpiar código y actualizar clave
	user.RecoveryCode = ""
	user.RecoveryExpires = nil
	user.Password = string(hashed)

	return uc.repo.Update(ctx, user)
}


func (uc *usuarioUseCase) SearchMentions(ctx context.Context, query string) ([]entity.Usuario, error) {
	return uc.repo.SearchMentions(ctx, query, 10)
}

func (uc *usuarioUseCase) GetByNames(ctx context.Context, names []string) ([]entity.Usuario, error) {
	return uc.repo.GetByNames(ctx, names)
}

func (uc *usuarioUseCase) Delete(ctx context.Context, id string) error {
	var urlsToDelete []string
	if uc.mediaCleaner != nil {
		if dbUser, err := uc.repo.GetByID(ctx, id); err == nil && dbUser != nil {
			if dbUser.FotoPerfil != "" {
				urlsToDelete = append(urlsToDelete, dbUser.FotoPerfil)
			}
			if dbUser.FotoPortada != "" {
				urlsToDelete = append(urlsToDelete, dbUser.FotoPortada)
			}
		}
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		return err
	}

	if uc.mediaCleaner != nil && len(urlsToDelete) > 0 {
		go uc.mediaCleaner.DeleteImagesByURLs(context.Background(), urlsToDelete)
	}
	return nil
}

func (uc *usuarioUseCase) getDefaultUserRoleID(ctx context.Context) string {
	// 1. Intentar por slug "user"
	role, err := uc.roleRepo.GetBySlug(ctx, "user")
	if err == nil && role != nil && role.IDRole != "" {
		return role.IDRole
	}

	// 2. Intentar por slug "usuario"
	role, err = uc.roleRepo.GetBySlug(ctx, "usuario")
	if err == nil && role != nil && role.IDRole != "" {
		return role.IDRole
	}

	// 3. Intentar por nombre Like
	role, err = uc.roleRepo.GetByNameLike(ctx, "usuario")
	if err == nil && role != nil && role.IDRole != "" {
		return role.IDRole
	}
	role, err = uc.roleRepo.GetByNameLike(ctx, "user")
	if err == nil && role != nil && role.IDRole != "" {
		return role.IDRole
	}

	// 4. Fallback al UUID oficial del rol de usuario sembrado en la BD (seed_inicial.sql)
	return "c0000000-0000-0000-0000-000000000002"
}

func (uc *usuarioUseCase) GetActividad(ctx context.Context, idUsuario string, page, limit int, tipo string) (*dto.UsuarioActividadResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	items, total, err := uc.repo.GetActividad(ctx, idUsuario, limit, offset, tipo)
	if err != nil {
		return nil, err
	}

	data := make([]dto.UsuarioActividadDTO, len(items))
	for i, it := range items {
		data[i] = dto.UsuarioActividadDTO{
			ID:          it.ID,
			Tipo:        it.Tipo,
			Severidad:   it.Severidad,
			Titulo:      it.Titulo,
			Descripcion: it.Descripcion,
			Fecha:       it.Fecha.Format(time.RFC3339),
			IP:          it.IP,
			Metadata:    it.Metadata,
		}
	}

	return &dto.UsuarioActividadResponse{
		Data:    data,
		Total:   total,
		Page:    page,
		Limit:   limit,
		HasMore: int64(offset+limit) < total,
	}, nil
}

func (uc *usuarioUseCase) RegistrarEventoModeracion(ctx context.Context, idModerador, accion, tipoObjetivo, idObjetivo, razon string) error {
	return uc.repo.RegistrarEventoModeracion(ctx, idModerador, accion, tipoObjetivo, idObjetivo, razon)
}


