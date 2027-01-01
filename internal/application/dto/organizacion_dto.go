package dto

import (
	"encoding/json"
	"mascotas/internal/domain/entity"
	"time"
)

type CreateOrganizacionSolicitudRequest struct {
	Tipo           string   `json:"tipo" binding:"required"`
	Nombre         string   `json:"nombre" binding:"required"`
	Descripcion    string   `json:"descripcion"`
	RUC            string   `json:"ruc"`
	WhatsApp       string   `json:"whatsapp"`
	EmailContacto  string   `json:"email_contacto"`
	RedSocialURL   string   `json:"red_social_url"`
	Actividades    []string `json:"actividades"`
	Departamento   string   `json:"departamento"`
	Provincia      string   `json:"provincia"`
	Distrito       string   `json:"distrito"`
	UbicacionTexto string   `json:"ubicacion_texto"`
	Direccion      string   `json:"direccion"`
	Latitud        *float64 `json:"latitud"`
	Longitud       *float64 `json:"longitud"`
}

type UpdateOrganizacionRequest struct {
	Nombre         *string          `json:"nombre"`
	Descripcion    *string          `json:"descripcion"`
	LogoURL        *string          `json:"logo_url"`
	PortadaURL     *string          `json:"portada_url"`
	RUC            *string          `json:"ruc"`
	WhatsApp       *string          `json:"whatsapp"`
	EmailContacto  *string          `json:"email_contacto"`
	RedSocialURL   *string          `json:"red_social_url"`
	Actividades    *[]string        `json:"actividades"`
	Horarios       *json.RawMessage `json:"horarios" swaggertype:"object"`
	Departamento   *string          `json:"departamento"`
	Provincia      *string          `json:"provincia"`
	Distrito       *string          `json:"distrito"`
	UbicacionTexto *string          `json:"ubicacion_texto"`
	Direccion      *string          `json:"direccion"`
	Latitud        *float64         `json:"latitud"`
	Longitud       *float64         `json:"longitud"`
}

type RevisarOrganizacionRequest struct {
	Accion        string `json:"accion" binding:"required"` // "aprobar" | "rechazar" | "suspender"
	MotivoRechazo string `json:"motivo_rechazo"`
}

type UpsertMiembroRequest struct {
	IDUsuario string `json:"id_usuario" binding:"required"`
	Rol       string `json:"rol" binding:"required"` // "admin" | "editor"
}

type InvitarMiembroRequest struct {
	IDUsuario string `json:"id_usuario"`
	Email     string `json:"email"`
	Rol       string `json:"rol" binding:"required"` // "admin" | "editor"
}

type ActualizarRolMiembroRequest struct {
	Rol string `json:"rol" binding:"required"` // "admin" | "editor"
}

type ResponderInvitacionRequest struct {
	Aceptar bool `json:"aceptar"`
}

type TransferirPropiedadRequest struct {
	NuevoOwnerID string `json:"nuevo_owner_id" binding:"required"`
}

type OrganizacionDTO struct {
	IDOrganizacion   string             `json:"id_organizacion"`
	IDUsuarioCreador string             `json:"id_usuario_creador"`
	Tipo             string             `json:"tipo"`
	Nombre           string             `json:"nombre"`
	Slug             string             `json:"slug"`
	Descripcion      string             `json:"descripcion"`
	LogoURL          string             `json:"logo_url"`
	PortadaURL       string             `json:"portada_url"`
	RUC              string             `json:"ruc,omitempty"`
	WhatsApp         string             `json:"whatsapp"`
	EmailContacto    string             `json:"email_contacto"`
	RedSocialURL     string             `json:"red_social_url"`
	Actividades      []string           `json:"actividades"`
	Horarios         json.RawMessage    `json:"horarios,omitempty" swaggertype:"object"`
	Departamento     string             `json:"departamento"`
	Provincia        string             `json:"provincia"`
	Distrito         string             `json:"distrito"`
	UbicacionTexto   string             `json:"ubicacion_texto"`
	Direccion        string             `json:"direccion"`
	Latitud          *float64           `json:"latitud,omitempty"`
	Longitud         *float64           `json:"longitud,omitempty"`
	Estado           string             `json:"estado"`
	Verificada       bool               `json:"verificada"`
	MotivoRechazo    string             `json:"motivo_rechazo,omitempty"`
	RevisadoEn       *time.Time         `json:"revisado_en,omitempty"`
	CreadoEn         time.Time          `json:"creado_en"`
	ActualizadoEn    time.Time          `json:"actualizado_en"`
	MiRol            string             `json:"mi_rol,omitempty"`
	Creador          *UsuarioResumenDTO `json:"creador,omitempty"`
}

type OrganizacionMiembroDTO struct {
	IDOrganizacion string             `json:"id_organizacion"`
	IDUsuario      string             `json:"id_usuario"`
	Rol            string             `json:"rol"`
	CreadoEn       time.Time          `json:"creado_en"`
	Usuario        *UsuarioResumenDTO `json:"usuario,omitempty"`
}

type OrganizacionResumenInvitacionDTO struct {
	IDOrganizacion string `json:"id_organizacion"`
	Nombre         string `json:"nombre"`
	Slug           string `json:"slug"`
	Tipo           string `json:"tipo"`
	LogoURL        string `json:"logo_url"`
	Verificada     bool   `json:"verificada"`
	UbicacionTexto string `json:"ubicacion_texto"`
}

type OrganizacionInvitacionDTO struct {
	IDInvitacion       string                            `json:"id_invitacion"`
	IDOrganizacion     string                            `json:"id_organizacion"`
	IDUsuario          string                            `json:"id_usuario"`
	InvitadoPor        string                            `json:"invitado_por"`
	Rol                string                            `json:"rol"`
	Estado             string                            `json:"estado"`
	CreadoEn           time.Time                         `json:"creado_en"`
	RespondidoEn       *time.Time                        `json:"respondido_en,omitempty"`
	Usuario            *UsuarioResumenDTO                `json:"usuario,omitempty"`
	InvitadoPorUsuario *UsuarioResumenDTO                `json:"invitado_por_usuario,omitempty"`
	Organizacion       *OrganizacionResumenInvitacionDTO `json:"organizacion,omitempty"`
}

type OrganizacionesPaginatedDTO struct {
	Data  []OrganizacionDTO `json:"data"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}

func ToOrganizacionDTO(o *entity.Organizacion) OrganizacionDTO {
	actividades := []string(o.Actividades)
	if actividades == nil {
		actividades = []string{}
	}
	res := OrganizacionDTO{
		IDOrganizacion:   o.IDOrganizacion,
		IDUsuarioCreador: o.IDUsuarioCreador,
		Tipo:             o.Tipo,
		Nombre:           o.Nombre,
		Slug:             o.Slug,
		Descripcion:      o.Descripcion,
		LogoURL:          o.LogoURL,
		PortadaURL:       o.PortadaURL,
		RUC:              o.RUC,
		WhatsApp:         o.WhatsApp,
		EmailContacto:    o.EmailContacto,
		RedSocialURL:     o.RedSocialURL,
		Actividades:      actividades,
		Horarios:         o.Horarios,
		Departamento:     o.Departamento,
		Provincia:        o.Provincia,
		Distrito:         o.Distrito,
		UbicacionTexto:   o.UbicacionTexto,
		Direccion:        o.Direccion,
		Latitud:          o.Latitud,
		Longitud:         o.Longitud,
		Estado:           o.Estado,
		Verificada:       o.Verificada,
		MotivoRechazo:    o.MotivoRechazo,
		RevisadoEn:       o.RevisadoEn,
		CreadoEn:         o.CreadoEn,
		ActualizadoEn:    o.ActualizadoEn,
		MiRol:            o.MiRol,
	}
	if o.Creador != nil && o.Creador.IDUsuario != "" {
		res.Creador = &UsuarioResumenDTO{
			IDUsuario:  o.Creador.IDUsuario,
			Nombre:     o.Creador.Nombre,
			FotoPerfil: o.Creador.FotoPerfil,
			Activo:     o.Creador.Activo,
		}
	}
	return res
}

func ToOrganizacionMiembroDTO(m *entity.OrganizacionMiembro) OrganizacionMiembroDTO {
	res := OrganizacionMiembroDTO{
		IDOrganizacion: m.IDOrganizacion,
		IDUsuario:      m.IDUsuario,
		Rol:            m.Rol,
		CreadoEn:       m.CreadoEn,
	}
	if m.Usuario != nil && m.Usuario.IDUsuario != "" {
		res.Usuario = &UsuarioResumenDTO{
			IDUsuario:  m.Usuario.IDUsuario,
			Nombre:     m.Usuario.Nombre,
			FotoPerfil: m.Usuario.FotoPerfil,
			Activo:     m.Usuario.Activo,
		}
	}
	return res
}

func ToOrganizacionInvitacionDTO(inv *entity.OrganizacionInvitacion) OrganizacionInvitacionDTO {
	res := OrganizacionInvitacionDTO{
		IDInvitacion:   inv.IDInvitacion,
		IDOrganizacion: inv.IDOrganizacion,
		IDUsuario:      inv.IDUsuario,
		InvitadoPor:    inv.InvitadoPor,
		Rol:            inv.Rol,
		Estado:         inv.Estado,
		CreadoEn:       inv.CreadoEn,
		RespondidoEn:   inv.RespondidoEn,
	}
	if inv.Usuario != nil && inv.Usuario.IDUsuario != "" {
		res.Usuario = &UsuarioResumenDTO{
			IDUsuario:  inv.Usuario.IDUsuario,
			Nombre:     inv.Usuario.Nombre,
			FotoPerfil: inv.Usuario.FotoPerfil,
			Activo:     inv.Usuario.Activo,
		}
	}
	if inv.InvitadoPorUsuario != nil && inv.InvitadoPorUsuario.IDUsuario != "" {
		res.InvitadoPorUsuario = &UsuarioResumenDTO{
			IDUsuario:  inv.InvitadoPorUsuario.IDUsuario,
			Nombre:     inv.InvitadoPorUsuario.Nombre,
			FotoPerfil: inv.InvitadoPorUsuario.FotoPerfil,
			Activo:     inv.InvitadoPorUsuario.Activo,
		}
	}
	if inv.Organizacion != nil && inv.Organizacion.IDOrganizacion != "" {
		res.Organizacion = &OrganizacionResumenInvitacionDTO{
			IDOrganizacion: inv.Organizacion.IDOrganizacion,
			Nombre:         inv.Organizacion.Nombre,
			Slug:           inv.Organizacion.Slug,
			Tipo:           inv.Organizacion.Tipo,
			LogoURL:        inv.Organizacion.LogoURL,
			Verificada:     inv.Organizacion.Verificada,
			UbicacionTexto: inv.Organizacion.UbicacionTexto,
		}
	}
	return res
}
