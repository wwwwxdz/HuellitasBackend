package dto

import (
	"encoding/json"
	"mascotas/internal/domain/entity"
	"time"
)

func ToUsuarioPublicoDTO(u entity.Usuario) UsuarioPublicoDTO {
	permisos := make([]PermisoDTO, 0)
	
	// Permisos heredados del ROL (si existe)
	if u.Role != nil {
		for _, p := range u.Role.Permisos {
			permisos = append(permisos, PermisoDTO{
				Vista:    p.Vista,
				Acciones: p.Acciones,
			})
		}
	}

	// Permisos manuales del usuario (si los tuviera, aunque ahora priorizamos roles)
	for _, p := range u.Permisos {
		// Evitar duplicados si ya existen por rol
		exists := false
		for _, ep := range permisos {
			if ep.Vista == p.Vista {
				exists = true
				break
			}
		}
		if !exists {
			permisos = append(permisos, PermisoDTO{
				Vista:    p.Vista,
				Acciones: p.Acciones,
			})
		}
	}

	var roleDTO *RoleDTO
	if u.Role != nil {
		dto := ToRoleDTO(*u.Role)
		roleDTO = &dto
	}

	// Filtrar permisos dinámicamente según restricciones activas
	permisosFiltrados := make([]PermisoDTO, 0)
	for _, p := range permisos {
		accionesFinales := make([]string, 0)
		for _, accion := range p.Acciones {
			if accion == "crear" {
				if p.Vista == "reportes" && u.Restricciones.IsRestricted("publicacion") {
					continue
				}
				if p.Vista == "comentarios" && u.Restricciones.IsRestricted("comentario") {
					continue
				}
				if p.Vista == "chat" && u.Restricciones.IsRestricted("chat") {
					continue
				}
			}
			accionesFinales = append(accionesFinales, accion)
		}
		if len(accionesFinales) > 0 {
			permisosFiltrados = append(permisosFiltrados, PermisoDTO{
				Vista:    p.Vista,
				Acciones: accionesFinales,
			})
		}
	}

	// Limpiar también los permisos dentro del objeto Role para que sean consistentes
	if roleDTO != nil {
		rolePermisosFiltrados := make(entity.PermisoList, 0)
		for _, p := range roleDTO.Permisos {
			accionesFinales := make([]string, 0)
			for _, accion := range p.Acciones {
				if accion == "crear" {
					if p.Vista == "reportes" && u.Restricciones.IsRestricted("publicacion") {
						continue
					}
					if p.Vista == "comentarios" && u.Restricciones.IsRestricted("comentario") {
						continue
					}
					if p.Vista == "chat" && u.Restricciones.IsRestricted("chat") {
						continue
					}
				}
				accionesFinales = append(accionesFinales, accion)
			}
			if len(accionesFinales) > 0 {
				rolePermisosFiltrados = append(rolePermisosFiltrados, entity.Permiso{
					Vista:    p.Vista,
					Acciones: accionesFinales,
				})
			}
		}
		roleDTO.Permisos = rolePermisosFiltrados
	}

	var baneadoHasta *string
	if u.BaneadoHasta != nil {
		s := u.BaneadoHasta.Format(time.RFC3339)
		baneadoHasta = &s
	}

	restricciones := make([]any, 0, len(u.Restricciones))
	for tipo, det := range u.Restricciones {
		restricciones = append(restricciones, map[string]any{
			"tipo":          tipo,
			"hasta":         det.BaneadoHasta.Format(time.RFC3339),
			"razon":         det.Motivo,
			"creado_en":     det.BaneadoEn.Format(time.RFC3339),
			"activo":        det.Activo,
			"baneado_por":   det.BaneadoPor,
		})
	}

	activo := isUserActive(u.UltimoPing, u.Activo)

	return UsuarioPublicoDTO{
		IDUsuario:     u.IDUsuario,
		Nombre:        u.Nombre,
		Email:         u.Email,
		Telefono:      u.Telefono,
		Departamento:  u.Departamento,
		Ciudad:        u.Ciudad,
		Provincia:     u.Provincia,
		Distrito:      u.Distrito,
		Latitud:                  func() *float64 { if u.Ubicacion != nil { return &u.Ubicacion.Lat }; return nil }(),
		Longitud:                 func() *float64 { if u.Ubicacion != nil { return &u.Ubicacion.Lng }; return nil }(),
		Radio:                    u.Radio,
		PreferenciasNotificacion: u.PreferenciasNotificacion,
		IDRol:                    u.IDRol,
		Role:          roleDTO,
		Permisos:      permisosFiltrados,
		DNIVerificado: u.DNIVerificado || u.IsVerificado,
		EstaBaneado:   u.EstaBaneado,
		BaneadoHasta:  baneadoHasta,
		Restricciones: restricciones,
		FotoPerfil:    u.FotoPerfil,
		FotoPortada:   u.FotoPortada,
		Bio:           u.Bio,
		Activo:        activo,
		CreadoEn:      u.CreadoEn.Format("Jan 02, 2006"),
		ReportesCreados:   &u.ReportesCreados,
		DenunciasHechas:   &u.DenunciasHechas,
		DenunciasRecibidas: &u.DenunciasRecibidas,
	}
}

func ToUsuarioAjustesDTO(u entity.Usuario) UsuarioAjustesDTO {
	var lat, lng *float64
	if u.Ubicacion != nil {
		lat = &u.Ubicacion.Lat
		lng = &u.Ubicacion.Lng
	}
	return UsuarioAjustesDTO{
		IDUsuario:     u.IDUsuario,
		Nombre:        u.Nombre,
		Email:         u.Email,
		Telefono:      u.Telefono,
		Bio:           u.Bio,
		FotoPerfil:    u.FotoPerfil,
		FotoPortada:   u.FotoPortada,
		Departamento:  u.Departamento,
		Provincia:     u.Provincia,
		Distrito:      u.Distrito,
		Ciudad:        u.Ciudad,
		Latitud:                  lat,
		Longitud:                 lng,
		Radio:                    u.Radio,
		PreferenciasNotificacion: u.PreferenciasNotificacion,
		DNIVerificado:            u.DNIVerificado || u.IsVerificado,
	}
}

func isUserActive(ultimoPing *time.Time, explicitActivo bool) bool {
	if explicitActivo {
		return true
	}
	if ultimoPing == nil {
		return false
	}
	diff := time.Since(*ultimoPing)
	if diff < 0 {
		diff = -diff // In case DB time is slightly ahead or timezone mismatched into the future
	}
	return diff < 90*time.Second
}

func ToUsuarioPublicoDTOList(usuarios []entity.Usuario) []UsuarioPublicoDTO {
	dtos := make([]UsuarioPublicoDTO, len(usuarios))
	for i, u := range usuarios {
		dtos[i] = ToUsuarioPublicoDTO(u)
	}
	return dtos
}

func ToUsuarioTablaDTO(u entity.Usuario) UsuarioTablaDTO {
	var roleDTO *RoleDTO
	if u.Role != nil {
		roleDTO = &RoleDTO{
			IDRole: u.Role.IDRole,
			Nombre: u.Role.Nombre,
			Slug:   u.Role.Slug,
			Color:  u.Role.Color,
		}
	}
	var baneadoHasta *string
	if u.BaneadoHasta != nil {
		s := u.BaneadoHasta.Format(time.RFC3339)
		baneadoHasta = &s
	}
	return UsuarioTablaDTO{
		IDUsuario:     u.IDUsuario,
		Nombre:        u.Nombre,
		Email:         u.Email,
		FotoPerfil:    u.FotoPerfil,
		IDRol:         u.IDRol,
		Role:          roleDTO,
		Activo:        isUserActive(u.UltimoPing, u.Activo),
		EstaBaneado:   u.EstaBaneado,
		BaneadoHasta:  baneadoHasta,
		DNIVerificado: u.DNIVerificado,
		CreadoEn:      u.CreadoEn.Format(time.RFC3339),
	}
}

func ToUsuarioTablaDTOList(usuarios []entity.Usuario) []UsuarioTablaDTO {
	dtos := make([]UsuarioTablaDTO, len(usuarios))
	for i, u := range usuarios {
		dtos[i] = ToUsuarioTablaDTO(u)
	}
	return dtos
}

func ToImagenMascotaDTO(i entity.ImagenMascota) ImagenMascotaDTO {
	return ImagenMascotaDTO{
		IDImagenMascota:  i.IDImagenMascota,
		IDReporteMascota: i.IDReporteMascota,
		URL:              i.URL,
		EsPrincipal:      i.EsPrincipal,
		EmbeddingModelo:  i.EmbeddingModelo,
		CreadoEn:         i.CreadoEn,
	}
}

func ToUsuarioResumenDTO(u entity.Usuario) UsuarioResumenDTO {
	return UsuarioResumenDTO{
		IDUsuario:  u.IDUsuario,
		Nombre:     u.Nombre,
		FotoPerfil: u.FotoPerfil,
		Activo:     isUserActive(u.UltimoPing, u.Activo),
	}
}

func ToChatDTO(c *entity.Chat) *ChatDTO {
	if c == nil || c.IDChat == "" {
		return nil
	}

	var ultimoMensaje *ChatUltimoMensajeDTO
	if len(c.Mensajes) > 0 {
		last := c.Mensajes[len(c.Mensajes)-1]
		ultimoMensaje = &ChatUltimoMensajeDTO{
			Contenido:               last.Contenido,
			CreadoEn:                last.CreadoEn,
			Leido:                   last.Leido,
			IDRemitente:             last.IDRemitente,
			IDOrganizacionRemitente: last.IDOrganizacionRemitente,
		}
	}

	return &ChatDTO{
		IDChat:          c.IDChat,
		CreadoEn:        c.CreadoEn,
		IDOrganizacion:  c.IDOrganizacion,
		Organizacion:    ToOrganizacionResumenDTO(c.Organizacion),
		UsuarioUno:      ToUsuarioResumenDTO(c.UsuarioUno),
		UsuarioDos:      ToUsuarioResumenDTO(c.UsuarioDos),
		UltimoMensaje:   ultimoMensaje,
		MensajesSinLeer: c.MensajesSinLeer,
	}
}

func ToOrganizacionResumenDTO(o *entity.Organizacion) *OrganizacionResumenDTO {
	if o == nil || o.IDOrganizacion == "" {
		return nil
	}
	return &OrganizacionResumenDTO{
		IDOrganizacion: o.IDOrganizacion,
		Nombre:         o.Nombre,
		Slug:           o.Slug,
		Tipo:           o.Tipo,
		LogoURL:        o.LogoURL,
		Verificada:     o.Verificada,
		UbicacionTexto: o.UbicacionTexto,
	}
}

func ToReporteMascotaDTO(r entity.ReporteMascota) ReporteMascotaDTO {
	var principal *ImagenMascotaDTO
	imagenesDTO := make([]ImagenMascotaDTO, len(r.Imagenes))
	for i, img := range r.Imagenes {
		dto := ToImagenMascotaDTO(img)
		imagenesDTO[i] = dto
		if img.EsPrincipal && principal == nil {
			principal = &dto
		}
	}

	// Si no hay principal marcada, usamos la primera
	if principal == nil && len(imagenesDTO) > 0 {
		principal = &imagenesDTO[0]
	}

	return ReporteMascotaDTO{
		IDReporteMascota:          r.IDReporteMascota,
		IDUsuario:                 r.IDUsuario,
		IDChat:                    r.IDChat,
		IDRaza:                    r.IDRaza,
		IDEspecie:                 r.IDEspecie,
		IDTamanio:                 r.IDTamanio,
		IDPelaje:                  r.IDPelaje,
		Tipo:                      r.Especie.Nombre,
		Raza:                      r.Raza.Nombre,
		Nombre:                    r.Nombre,
		Caracteristicas:           r.Caracteristicas,
		Descripcion:               r.Descripcion,
		Estado:                    r.Estado,
		Latitud:                   func() float64 { if r.Ubicacion != nil { return r.Ubicacion.Lat }; return 0 }(),
		Longitud:                  func() float64 { if r.Ubicacion != nil { return r.Ubicacion.Lng }; return 0 }(),
		FechaAvistamiento:         r.FechaAvistamiento,
		HoraAvistamiento:          r.HoraAvistamiento,
		EstaArchivado:             r.EstaArchivado,
		CreadoEn:                  r.CreadoEn,
		ActualizadoEn:             r.ActualizadoEn,
		Ubicacion:                 r.Direccion,
		Departamento:              r.Departamento,
		Provincia:                 r.Provincia,
		Distrito:                  r.Distrito,
		ImagenPrincipal:           principal,
		Usuario:                   ToUsuarioPublicoDTO(r.Usuario),
		Organizacion:              ToOrganizacionResumenDTO(r.Organizacion),
		Chat:                      ToChatDTO(r.Chat),
		Imagenes:                  imagenesDTO,
		TotalComentarios:          r.TotalComentarios,
		TotalLikes:                r.TotalLikes,
		LikedPorUsuario:           r.LikedPorUsuario,
		CompartidoPorID:           r.CompartidoPorID,
		CompartidoPorNombre:       r.CompartidoPorNombre,
		CreadoEnFeed:              r.CreadoEnFeed,
		EstaCompartido:            r.EstaCompartido,
		TotalCompartidos:          r.TotalCompartidos,
		Collar:                    r.Collar,
		CollarColor:               r.CollarColor,
		Recompensa:                r.Recompensa,
		MontoRecompensa:           r.MontoRecompensa,
		HistoriaReencuentro:       r.HistoriaReencuentro,
		FotoReencuentro:           r.FotoReencuentro,
		ReunidoEn:                 r.ReunidoEn,
		ReunidoConAyudaApp:        r.ReunidoConAyudaApp,
		IDUsuarioAyudante:         r.IDUsuarioAyudante,
		IDAvistamientoClave:       r.IDAvistamientoClave,
	}
}

func ToReporteMascotaSimplificadoDTO(r entity.ReporteMascota) ReporteMascotaSimplificadoDTO {
	dto := ToReporteMascotaDTO(r)
	return ReporteMascotaSimplificadoDTO{
		IDReporteMascota: dto.IDReporteMascota,
		Nombre:           dto.Nombre,
		Tipo:             dto.Tipo,
		Raza:             dto.Raza,
		IDEspecie:         dto.IDEspecie,
		IDRaza:            dto.IDRaza,
		IDTamanio:         dto.IDTamanio,
		IDPelaje:          dto.IDPelaje,
		Estado:           dto.Estado,
		Ubicacion:        dto.Ubicacion,
		Departamento:     dto.Departamento,
		Provincia:        dto.Provincia,
		Distrito:         dto.Distrito,
		Descripcion:      dto.Descripcion,
		CreadoEn:         dto.CreadoEn,
		Latitud:          dto.Latitud,
		Longitud:         dto.Longitud,
		ImagenPrincipal:  dto.ImagenPrincipal,
		Usuario:          ToUsuarioResumenDTO(r.Usuario),
		Organizacion:     dto.Organizacion,
		Imagenes:         dto.Imagenes,
		TotalComentarios: r.TotalComentarios,
		TotalLikes:       r.TotalLikes,
		LikedPorUsuario:  r.LikedPorUsuario,
		CompartidoPorID:     r.CompartidoPorID,
		CompartidoPorNombre: r.CompartidoPorNombre,
		CreadoEnFeed:        r.CreadoEnFeed,
		EstaCompartido:      r.EstaCompartido,
		TotalCompartidos:    r.TotalCompartidos,
		Collar:            dto.Collar,
		CollarColor:       dto.CollarColor,
		Recompensa:        dto.Recompensa,
		MontoRecompensa:   dto.MontoRecompensa,
		Caracteristicas:   dto.Caracteristicas,
		HistoriaReencuentro: dto.HistoriaReencuentro,
		FotoReencuentro:     dto.FotoReencuentro,
		ReunidoEn:           dto.ReunidoEn,
		ReunidoConAyudaApp:  dto.ReunidoConAyudaApp,
	}
}

func ToReporteMascotaSimplificadoDTOList(reportes []entity.ReporteMascota) []ReporteMascotaSimplificadoDTO {
	dtos := make([]ReporteMascotaSimplificadoDTO, len(reportes))
	for i, r := range reportes {
		dtos[i] = ToReporteMascotaSimplificadoDTO(r)
	}
	return dtos
}

func ToReporteMascotaDTOList(reportes []entity.ReporteMascota) []ReporteMascotaDTO {
	dtos := make([]ReporteMascotaDTO, len(reportes))
	for i, r := range reportes {
		dtos[i] = ToReporteMascotaDTO(r)
	}
	return dtos
}

func ToMensajeDTO(m entity.Mensaje) MensajeDTO {
	dto := MensajeDTO{
		IDMensaje:               m.IDMensaje,
		IDChat:                  m.IDChat,
		IDOrganizacionRemitente: m.IDOrganizacionRemitente,
		Contenido:               m.Contenido,
		Tipo:                    m.Tipo,
		IDReporteMascota:        m.IDReporteMascota,
		Leido:                   m.Leido,
		CreadoEn:                m.CreadoEn,
		Remitente:               ToUsuarioResumenDTO(m.Remitente),
	}

	// Si es un mensaje de tipo reporte y tiene el reporte cargado, incluirlo en formato ligero
	if m.Tipo == entity.TipoMensajeReporte && m.ReporteMascota != nil {
		reporteDTO := ToReporteMascotaCardDTO(*m.ReporteMascota)
		dto.ReporteMascota = &reporteDTO
	}

	return dto
}

func ToRegistroModeracionDTO(r entity.RegistroModeracion) RegistroModeracionDTO {
	dto := RegistroModeracionDTO{
		IDModeracion:        r.IDModeracion,
		IDUsuarioModerador:  r.IDUsuarioModerador,
		Moderador:           ToUsuarioPublicoDTO(r.Moderador),
		Accion:              r.Accion,
		TipoObjetivo:        r.TipoObjetivo,
		IDObjetivo:          r.IDObjetivo,
		NombreObjetivo:      r.NombreObjetivo,
		Razon:               r.Razon,
		TipoRestriccion:     r.TipoRestriccion,
		DiasBaneado:         r.DiasBaneado,
		Revertido:           r.Revertido,
		IDUsuarioRevertidor: r.IDUsuarioRevertidor,
		RevertidoEn:         r.RevertidoEn,
		CreadoEn:            r.CreadoEn,
	}
	if r.IDUsuarioRevertidor != nil && r.Revertidor.IDUsuario != "" {
		revertidorDTO := ToUsuarioPublicoDTO(r.Revertidor)
		dto.Revertidor = &revertidorDTO
	}
	return dto
}

func ToRegistroModeracionDTOList(registros []entity.RegistroModeracion) []RegistroModeracionDTO {
	dtos := make([]RegistroModeracionDTO, len(registros))
	for i, r := range registros {
		dtos[i] = ToRegistroModeracionDTO(r)
	}
	return dtos
}

func ToDenunciaDTO(d entity.Denuncia) DenunciaDTO {
	return DenunciaDTO{
		IDDenuncia:    d.IDDenuncia,
		IDDenunciante: d.IDDenunciante,
		Denunciante:   ToUsuarioPublicoDTO(d.Denunciante),
		TipoObjetivo:  d.TipoObjetivo,
		IDObjetivo:    d.IDObjetivo,
		Motivo:        d.Motivo,
		Descripcion:   d.Descripcion,
		Estado:        d.Estado,
		ObjetivoNombre: d.ObjetivoNombre,
		ObjetivoImagen: d.ObjetivoImagen,
		ObjetivoUsuarioID:     d.ObjetivoUsuarioID,
		ObjetivoUsuarioNombre: d.ObjetivoUsuarioNombre,
		CreadoEn:      d.CreadoEn,
		RevisadoEn:    d.RevisadoEn,
	}
}

func ToDenunciaDTOList(denuncias []entity.Denuncia) []DenunciaDTO {
	dtos := make([]DenunciaDTO, len(denuncias))
	for i, d := range denuncias {
		dtos[i] = ToDenunciaDTO(d)
	}
	return dtos
}

func ToReporteMascotaPuntoMapaDTO(r entity.ReporteMascota) ReporteMascotaPuntoMapaDTO {
	var foto string
	if len(r.Imagenes) > 0 {
		foto = r.Imagenes[0].URL
	}
	return ReporteMascotaPuntoMapaDTO{
		IDReporteMascota: r.IDReporteMascota,
		Nombre:           r.Nombre,
		Estado:           r.Estado,
		Latitud:          func() float64 { if r.Ubicacion != nil { return r.Ubicacion.Lat }; return 0 }(),
		Longitud:         func() float64 { if r.Ubicacion != nil { return r.Ubicacion.Lng }; return 0 }(),
		IDEspecie:        r.IDEspecie,
		FotoPrincipal:    foto,
	}
}

func ToReporteMascotaPuntoMapaDTOList(reportes []entity.ReporteMascota) []ReporteMascotaPuntoMapaDTO {
	dtos := make([]ReporteMascotaPuntoMapaDTO, len(reportes))
	for i, r := range reportes {
		dtos[i] = ToReporteMascotaPuntoMapaDTO(r)
	}
	return dtos
}

func ToReporteMascotaCardDTO(r entity.ReporteMascota) ReporteMascotaCardDTO {
	const maxImagenesCard = 6
	imagenes := make([]string, 0, min(len(r.Imagenes), maxImagenesCard))
	for _, img := range r.Imagenes {
		if img.URL != "" {
			imagenes = append(imagenes, img.URL)
			if len(imagenes) == maxImagenesCard {
				break
			}
		}
	}

	sexo := ""
	condicionEncontrado := ""
	recompensa := r.Recompensa
	if len(r.Caracteristicas) > 0 {
		var car map[string]interface{}
		if err := json.Unmarshal(r.Caracteristicas, &car); err == nil {
			if rawSexo, ok := car["sexo"].(string); ok {
				sexo = rawSexo
			}
			if r.Estado == 1 {
				if rawCond, ok := car["condicion_encontrado"].(string); ok {
					condicionEncontrado = rawCond
				}
			}
			if recompensa == nil {
				if rawRec, ok := car["recompensa"].(bool); ok {
					recompensa = &rawRec
				}
			}
		}
	}

	var usuarioCard *UsuarioResumenDTO
	if r.Usuario.IDUsuario != "" || r.Usuario.Nombre != "" {
		u := ToUsuarioResumenDTO(r.Usuario)
		usuarioCard = &u
	}

	return ReporteMascotaCardDTO{
		IDReporteMascota:    r.IDReporteMascota,
		Nombre:              r.Nombre,
		Tipo:                r.Especie.Nombre,
		Estado:              r.Estado,
		Sexo:                sexo,
		CondicionEncontrado: condicionEncontrado,
		CreadoEn:            r.CreadoEn,
		ReunidoEn:           r.ReunidoEn,
		Ubicacion:           r.Direccion,
		Distrito:            r.Distrito,
		Departamento:        r.Departamento,
		Recompensa:          recompensa,
		MontoRecompensa:     r.MontoRecompensa,
		Imagenes:            imagenes,
		Usuario:             usuarioCard,
		Organizacion:        ToOrganizacionResumenDTO(r.Organizacion),
	}
}

func ToReporteMascotaCardDTOList(reportes []entity.ReporteMascota) []ReporteMascotaCardDTO {
	dtos := make([]ReporteMascotaCardDTO, len(reportes))
	for i, r := range reportes {
		dtos[i] = ToReporteMascotaCardDTO(r)
	}
	return dtos
}

func ToReporteMascotaFeedDTO(r entity.ReporteMascota) ReporteMascotaFeedDTO {
	const maxImagenesFeed = 6
	imagenes := make([]string, 0, min(len(r.Imagenes), maxImagenesFeed))
	for _, img := range r.Imagenes {
		if img.URL != "" {
			imagenes = append(imagenes, img.URL)
			if len(imagenes) == maxImagenesFeed {
				break
			}
		}
	}

	collar := r.Collar != nil && *r.Collar
	collarColor := ""
	if collar && r.CollarColor != nil {
		collarColor = *r.CollarColor
	}
	recompensa := r.Recompensa != nil && *r.Recompensa
	montoRecompensa := 0.0
	if recompensa {
		montoRecompensa = r.MontoRecompensa
	}

	// Si hay distrito, no hace falta mandar la dirección larga en el feed
	ubicacion := ""
	if r.Distrito == "" {
		ubicacion = r.Direccion
	}

	return ReporteMascotaFeedDTO{
		IDReporteMascota:    r.IDReporteMascota,
		Nombre:              r.Nombre,
		Tipo:                r.Especie.Nombre,
		Raza:                r.Raza.Nombre,
		Estado:              r.Estado,
		Ubicacion:           ubicacion,
		Provincia:           r.Provincia,
		Distrito:            r.Distrito,
		Descripcion:         r.Descripcion,
		CreadoEn:            r.CreadoEn,
		ReunidoEn:           r.ReunidoEn,
		Usuario:             ToUsuarioResumenDTO(r.Usuario),
		Organizacion:        ToOrganizacionResumenDTO(r.Organizacion),
		Imagenes:            imagenes,
		TotalLikes:          r.TotalLikes,
		LikedPorUsuario:     r.LikedPorUsuario,
		TotalComentarios:    r.TotalComentarios,
		TotalCompartidos:    r.TotalCompartidos,
		EstaCompartido:      r.EstaCompartido,
		CompartidoPorID:     r.CompartidoPorID,
		CompartidoPorNombre: r.CompartidoPorNombre,
		Collar:              collar,
		CollarColor:         collarColor,
		Recompensa:          recompensa,
		MontoRecompensa:     montoRecompensa,
	}
}

func ToReporteMascotaFeedDTOList(reportes []entity.ReporteMascota) []ReporteMascotaFeedDTO {
	dtos := make([]ReporteMascotaFeedDTO, len(reportes))
	for i, r := range reportes {
		dtos[i] = ToReporteMascotaFeedDTO(r)
	}
	return dtos
}

func ToColeccionDTO(c entity.Coleccion) ColeccionDTO {
	return ColeccionDTO{
		IDColeccion:   c.IDColeccion,
		IDUsuario:     c.IDUsuario,
		Nombre:        c.Nombre,
		Descripcion:   c.Descripcion,
		EsPrivada:     c.EsPrivada,
		TotalReportes: c.TotalReportes,
		PortadaURL:    c.PortadaURL,
		CreadoEn:      c.CreadoEn,
		ActualizadoEn: c.ActualizadoEn,
	}
}

func ToColeccionDTOList(colecciones []entity.Coleccion) []ColeccionDTO {
	dtos := make([]ColeccionDTO, len(colecciones))
	for i, c := range colecciones {
		dtos[i] = ToColeccionDTO(c)
	}
	return dtos
}

func ToGuardadoReporteDTO(g entity.GuardadoReporte) GuardadoReporteDTO {
	nombreColeccion := ""
	if g.Coleccion != nil {
		nombreColeccion = g.Coleccion.Nombre
	}
	return GuardadoReporteDTO{
		IDUsuario:        g.IDUsuario,
		IDReporteMascota: g.IDReporteMascota,
		IDColeccion:      g.IDColeccion,
		NombreColeccion:  nombreColeccion,
		CreadoEn:         g.CreadoEn,
		ReporteMascota:   ToReporteMascotaSimplificadoDTO(g.ReporteMascota),
	}
}

func ToGuardadoReporteDTOList(guardados []entity.GuardadoReporte) []GuardadoReporteDTO {
	dtos := make([]GuardadoReporteDTO, len(guardados))
	for i, g := range guardados {
		dtos[i] = ToGuardadoReporteDTO(g)
	}
	return dtos
}

func ToGuardadoReporteCardDTOListFromSimplificado(items []GuardadoReporteDTO) []GuardadoReporteCardDTO {
	dtos := make([]GuardadoReporteCardDTO, len(items))
	for i, g := range items {
		r := g.ReporteMascota
		imagenes := make([]string, 0, len(r.Imagenes))
		for _, img := range r.Imagenes {
			if img.URL != "" {
				imagenes = append(imagenes, img.URL)
				if len(imagenes) == 6 {
					break
				}
			}
		}
		if len(imagenes) == 0 && r.ImagenPrincipal != nil && r.ImagenPrincipal.URL != "" {
			imagenes = append(imagenes, r.ImagenPrincipal.URL)
		}
		dtos[i] = GuardadoReporteCardDTO{
			IDUsuario:        g.IDUsuario,
			IDReporteMascota: g.IDReporteMascota,
			IDColeccion:      g.IDColeccion,
			NombreColeccion:  g.NombreColeccion,
			CreadoEn:         g.CreadoEn,
			ReporteMascota: ReporteMascotaCardDTO{
				IDReporteMascota: r.IDReporteMascota,
				Nombre:           r.Nombre,
				Tipo:             r.Tipo,
				Estado:           r.Estado,
				CreadoEn:         r.CreadoEn,
				Ubicacion:        r.Ubicacion,
				Distrito:         r.Distrito,
				Departamento:     r.Departamento,
				Recompensa:       r.Recompensa,
				MontoRecompensa:  r.MontoRecompensa,
				Imagenes:         imagenes,
			},
		}
	}
	return dtos
}


