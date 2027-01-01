package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Tipos de organización aliados
const (
	OrgTipoVeterinaria = "veterinaria"
	OrgTipoAlbergue    = "albergue"
	OrgTipoRescatista  = "rescatista"
)

// Estados de moderación de una organización
const (
	OrgEstadoPendiente  = "pendiente"
	OrgEstadoAprobado   = "aprobado"
	OrgEstadoRechazado  = "rechazado"
	OrgEstadoSuspendido = "suspendido"
)

// Roles de los administradores dentro de una organización (estilo Páginas)
const (
	OrgRolOwner  = "owner"
	OrgRolAdmin  = "admin"
	OrgRolEditor = "editor"
)

// Estados de invitación a una organización
const (
	OrgInvitacionPendiente = "pendiente"
	OrgInvitacionAceptada  = "aceptada"
	OrgInvitacionRechazada = "rechazada"
	OrgInvitacionCancelada = "cancelada"
)

// Tipos y estados de eventos de organización (Fase 2)
const (
	EventoTipoEsterilizacion = "esterilizacion"
	EventoTipoVacunacion     = "vacunacion"
	EventoTipoCaritativo     = "caritativo"
	EventoTipoAdopcion       = "adopcion"
	EventoTipoOtro           = "otro"

	EventoEstadoBorrador   = "borrador"
	EventoEstadoPublicado  = "publicado"
	EventoEstadoFinalizado = "finalizado"
	EventoEstadoCancelado  = "cancelado"

	EventoAccionCreado    = "creado"
	EventoAccionEditado   = "editado"
	EventoAccionEstado    = "estado"
	EventoAccionEliminado = "eliminado"
)

// StringList serializa un []string como JSONB en PostgreSQL.
type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringList) Scan(value interface{}) error {
	if value == nil {
		*s = StringList{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("tipo no soportado para StringList: %T", value)
	}
	if len(raw) == 0 {
		*s = StringList{}
		return nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		*s = StringList{}
		return nil
	}
	*s = StringList(list)
	return nil
}

// Organizacion representa una veterinaria, albergue o colectivo administrado por separado del perfil personal.
type Organizacion struct {
	IDOrganizacion   string          `gorm:"column:id_organizacion;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_organizacion"`
	IDUsuarioCreador string          `gorm:"column:id_usuario_creador;type:uuid;not null" json:"id_usuario_creador"`
	Tipo             string          `gorm:"column:tipo;type:varchar(20);not null" json:"tipo"`
	Nombre           string          `gorm:"column:nombre;type:varchar(150);not null" json:"nombre"`
	Slug             string          `gorm:"column:slug;type:varchar(160);uniqueIndex;not null" json:"slug"`
	Descripcion      string          `gorm:"column:descripcion;type:text;not null;default:''" json:"descripcion"`
	LogoURL          string          `gorm:"column:logo_url;type:text;not null;default:''" json:"logo_url"`
	PortadaURL       string          `gorm:"column:portada_url;type:text;not null;default:''" json:"portada_url"`
	RUC              string          `gorm:"column:ruc;type:varchar(20);not null;default:''" json:"ruc"`
	WhatsApp         string          `gorm:"column:whatsapp;type:varchar(30);not null;default:''" json:"whatsapp"`
	EmailContacto    string          `gorm:"column:email_contacto;type:varchar(150);not null;default:''" json:"email_contacto"`
	RedSocialURL     string          `gorm:"column:red_social_url;type:text;not null;default:''" json:"red_social_url"`
	Actividades      StringList      `gorm:"column:actividades;type:jsonb;not null;default:'[]'" json:"actividades"`
	Horarios         json.RawMessage `gorm:"column:horarios;type:jsonb;not null;default:'{}'" json:"horarios" swaggertype:"object"`
	Departamento     string          `gorm:"column:departamento;type:varchar(100);not null;default:''" json:"departamento"`
	Provincia        string          `gorm:"column:provincia;type:varchar(100);not null;default:''" json:"provincia"`
	Distrito         string          `gorm:"column:distrito;type:varchar(100);not null;default:''" json:"distrito"`
	UbicacionTexto   string          `gorm:"column:ubicacion_texto;type:varchar(200);not null;default:''" json:"ubicacion_texto"`
	Direccion        string          `gorm:"column:direccion;type:varchar(250);not null;default:''" json:"direccion"`
	Latitud          *float64        `gorm:"column:latitud;type:numeric" json:"latitud,omitempty"`
	Longitud         *float64        `gorm:"column:longitud;type:numeric" json:"longitud,omitempty"`
	Ubicacion        *Point          `gorm:"column:ubicacion;type:geography(Point, 4326)" json:"ubicacion,omitempty"`
	Estado           string          `gorm:"column:estado;type:varchar(20);not null;default:'pendiente'" json:"estado"`
	Verificada       bool            `gorm:"column:verificada;not null;default:false" json:"verificada"`
	MotivoRechazo    string          `gorm:"column:motivo_rechazo;type:text;not null;default:''" json:"motivo_rechazo,omitempty"`
	RevisadoPor      *string         `gorm:"column:revisado_por;type:uuid" json:"revisado_por,omitempty"`
	RevisadoEn       *time.Time      `gorm:"column:revisado_en" json:"revisado_en,omitempty"`
	CreadoEn         time.Time       `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
	ActualizadoEn    time.Time       `gorm:"column:actualizado_en;autoUpdateTime" json:"actualizado_en"`
	Eliminado        int             `gorm:"column:eliminado;not null;default:0" json:"eliminado"`

	// Relaciones y campos virtuales
	Creador *Usuario `gorm:"foreignKey:IDUsuarioCreador;references:IDUsuario" json:"creador,omitempty"`
	MiRol   string   `gorm:"-" json:"mi_rol,omitempty"`
}

func (Organizacion) TableName() string {
	return "organizaciones"
}

// OrganizacionMiembro relaciona usuarios administradores/editores con una organización.
type OrganizacionMiembro struct {
	IDOrganizacion string    `gorm:"column:id_organizacion;type:uuid;primaryKey" json:"id_organizacion"`
	IDUsuario      string    `gorm:"column:id_usuario;type:uuid;primaryKey" json:"id_usuario"`
	Rol            string    `gorm:"column:rol;type:varchar(20);not null;default:'editor'" json:"rol"`
	CreadoEn       time.Time `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`

	Usuario *Usuario `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
}

func (OrganizacionMiembro) TableName() string {
	return "organizacion_miembros"
}

// OrganizacionInvitacion representa una invitación pendiente o resuelta para unirse al equipo de una organización.
type OrganizacionInvitacion struct {
	IDInvitacion   string     `gorm:"column:id_invitacion;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_invitacion"`
	IDOrganizacion string     `gorm:"column:id_organizacion;type:uuid;not null" json:"id_organizacion"`
	IDUsuario      string     `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	InvitadoPor    string     `gorm:"column:invitado_por;type:uuid;not null" json:"invitado_por"`
	Rol            string     `gorm:"column:rol;type:varchar(20);not null;default:'editor'" json:"rol"`
	Estado         string     `gorm:"column:estado;type:varchar(20);not null;default:'pendiente'" json:"estado"`
	CreadoEn       time.Time  `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
	RespondidoEn   *time.Time `gorm:"column:respondido_en" json:"respondido_en,omitempty"`

	Organizacion       *Organizacion `gorm:"foreignKey:IDOrganizacion;references:IDOrganizacion" json:"organizacion,omitempty"`
	Usuario            *Usuario      `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
	InvitadoPorUsuario *Usuario      `gorm:"foreignKey:InvitadoPor;references:IDUsuario" json:"invitado_por_usuario,omitempty"`
}

func (OrganizacionInvitacion) TableName() string {
	return "organizacion_invitaciones"
}

// EventoOrganizacion representa campañas de esterilización, vacunación o eventos caritativos publicados por una organización.
type EventoOrganizacion struct {
	IDEvento         string     `gorm:"column:id_evento;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_evento"`
	IDOrganizacion   string     `gorm:"column:id_organizacion;type:uuid;not null" json:"id_organizacion"`
	IDUsuarioAutor   string     `gorm:"column:id_usuario_autor;type:uuid;not null" json:"id_usuario_autor"`
	Tipo             string     `gorm:"column:tipo;type:varchar(30);not null" json:"tipo"`
	Titulo           string     `gorm:"column:titulo;type:varchar(160);not null" json:"titulo"`
	Descripcion      string     `gorm:"column:descripcion;type:text;not null;default:''" json:"descripcion"`
	ImagenURL        string     `gorm:"column:imagen_url;type:text;not null;default:''" json:"imagen_url"`
	FechaInicio      time.Time  `gorm:"column:fecha_inicio;not null" json:"fecha_inicio"`
	FechaFin         *time.Time `gorm:"column:fecha_fin" json:"fecha_fin,omitempty"`
	EsGratuito       bool       `gorm:"column:es_gratuito;not null;default:true" json:"es_gratuito"`
	CostoReferencial float64    `gorm:"column:costo_referencial;type:numeric;not null;default:0" json:"costo_referencial"`
	CuposTotales     *int       `gorm:"column:cupos_totales" json:"cupos_totales,omitempty"`
	URLInscripcion   string     `gorm:"column:url_inscripcion;type:text;not null;default:''" json:"url_inscripcion"`
	WhatsAppInfo     string     `gorm:"column:whatsapp_info;type:varchar(30);not null;default:''" json:"whatsapp_info"`
	Direccion        string     `gorm:"column:direccion;type:varchar(250);not null;default:''" json:"direccion"`
	Departamento     string     `gorm:"column:departamento;type:varchar(100);not null;default:''" json:"departamento"`
	Distrito         string     `gorm:"column:distrito;type:varchar(100);not null;default:''" json:"distrito"`
	Latitud          *float64   `gorm:"column:latitud;type:numeric" json:"latitud,omitempty"`
	Longitud         *float64   `gorm:"column:longitud;type:numeric" json:"longitud,omitempty"`
	Ubicacion        *Point     `gorm:"column:ubicacion;type:geography(Point, 4326)" json:"ubicacion,omitempty"`
	Estado           string     `gorm:"column:estado;type:varchar(20);not null;default:'publicado'" json:"estado"`
	EditadoEn        *time.Time `gorm:"column:editado_en" json:"editado_en,omitempty"`
	CreadoEn         time.Time  `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`
	ActualizadoEn    time.Time  `gorm:"column:actualizado_en;autoUpdateTime" json:"actualizado_en"`
	Eliminado        int        `gorm:"column:eliminado;not null;default:0" json:"eliminado"`

	Organizacion *Organizacion `gorm:"foreignKey:IDOrganizacion;references:IDOrganizacion" json:"organizacion,omitempty"`
}

func (EventoOrganizacion) TableName() string {
	return "eventos_organizacion"
}

// HistorialEventoOrganizacion registra auditoría ligera campo por campo de cada cambio en un evento.
type HistorialEventoOrganizacion struct {
	IDHistorialEvento string          `gorm:"column:id_historial_evento;type:uuid;primaryKey;default:gen_random_uuid()" json:"id_historial_evento"`
	IDEvento          string          `gorm:"column:id_evento;type:uuid;not null" json:"id_evento"`
	IDUsuario         string          `gorm:"column:id_usuario;type:uuid;not null" json:"id_usuario"`
	Origen            string          `gorm:"column:origen;type:varchar(20);not null;default:'organizacion'" json:"origen"` // 'organizacion' | 'moderacion'
	Accion            string          `gorm:"column:accion;type:varchar(20);not null" json:"accion"`
	Cambios           json.RawMessage `gorm:"column:cambios;type:jsonb;not null;default:'{}'" json:"cambios" swaggertype:"object"`
	CreadoEn          time.Time       `gorm:"column:creado_en;autoCreateTime" json:"creado_en"`

	Usuario *Usuario `gorm:"foreignKey:IDUsuario;references:IDUsuario" json:"usuario,omitempty"`
}

func (HistorialEventoOrganizacion) TableName() string {
	return "historial_eventos_organizacion"
}

func IsValidOrgTipo(tipo string) bool {
	switch tipo {
	case OrgTipoVeterinaria, OrgTipoAlbergue, OrgTipoRescatista:
		return true
	default:
		return false
	}
}

func IsValidOrgRol(rol string) bool {
	switch rol {
	case OrgRolOwner, OrgRolAdmin, OrgRolEditor:
		return true
	default:
		return false
	}
}

func IsValidEventoTipo(tipo string) bool {
	switch tipo {
	case EventoTipoEsterilizacion, EventoTipoVacunacion, EventoTipoCaritativo, EventoTipoAdopcion, EventoTipoOtro:
		return true
	default:
		return false
	}
}

func IsValidEventoEstado(estado string) bool {
	switch estado {
	case EventoEstadoBorrador, EventoEstadoPublicado, EventoEstadoFinalizado, EventoEstadoCancelado:
		return true
	default:
		return false
	}
}
