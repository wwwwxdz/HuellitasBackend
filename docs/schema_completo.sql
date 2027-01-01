-- =============================================================================
-- ESQUEMA COMPLETO DE BASE DE DATOS - HUELLITAS BACKEND (33 TABLAS)
-- Generado para ejecucion directa en el SQL Editor de Supabase Studio
-- =============================================================================

-- Extensiones requeridas
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS vector;

-- ==========================================
-- 1. TABLAS BASE (SIN DEPENDENCIAS FK)
-- ==========================================

-- 1. roles
CREATE TABLE IF NOT EXISTS public.roles (
    id_role UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    descripcion TEXT,
    permisos JSONB DEFAULT '[]'::jsonb,
    color VARCHAR(20) DEFAULT '#6366f1',
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 2. especies
CREATE TABLE IF NOT EXISTS public.especies (
    id_especie UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    icono_url TEXT DEFAULT '',
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 3. colores
CREATE TABLE IF NOT EXISTS public.colores (
    id_color UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre VARCHAR(50) NOT NULL UNIQUE,
    hex VARCHAR(7) NOT NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 4. codigos_registro
CREATE TABLE IF NOT EXISTS public.codigos_registro (
    email VARCHAR(255) PRIMARY KEY,
    codigo VARCHAR(6) NOT NULL,
    expira_en TIMESTAMP WITH TIME ZONE NOT NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 5. registro_usos
CREATE TABLE IF NOT EXISTS public.registro_usos (
    id_registro_uso UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID,
    accion VARCHAR NOT NULL,
    entidad_tipo VARCHAR,
    id_entidad UUID,
    ip VARCHAR,
    metadata JSONB DEFAULT '{}'::jsonb,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 5b. tamanios
CREATE TABLE IF NOT EXISTS public.tamanios (
    id_tamanio UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(50) NOT NULL UNIQUE,
    descripcion TEXT,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 5c. pelajes
CREATE TABLE IF NOT EXISTS public.pelajes (
    id_pelaje UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(50) NOT NULL UNIQUE,
    descripcion TEXT,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ==========================================
-- 2. TABLAS DE USUARIO Y NIVELES 1-2
-- ==========================================

-- 6. usuarios
CREATE TABLE IF NOT EXISTS public.usuarios (
    id_usuario UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    telefono TEXT NOT NULL,
    password TEXT,
    departamento TEXT DEFAULT '',
    ciudad TEXT DEFAULT '',
    provincia TEXT DEFAULT '',
    distrito TEXT DEFAULT '',
    foto_perfil TEXT,
    foto_portada TEXT,
    bio TEXT,
    dni_verificado BOOLEAN DEFAULT false,
    is_verificado BOOLEAN DEFAULT false,
    id_role UUID REFERENCES public.roles(id_role) ON DELETE SET NULL,
    permisos JSONB DEFAULT '[]'::jsonb,
    esta_baneado BOOLEAN DEFAULT false,
    baneado_hasta TIMESTAMP WITH TIME ZONE,
    restricciones JSONB DEFAULT '{}'::jsonb,
    ultimo_login TIMESTAMP WITH TIME ZONE,
    ultimo_ping TIMESTAMP WITH TIME ZONE,
    ubicacion GEOGRAPHY(Point, 4326),
    radio NUMERIC,
    recovery_code VARCHAR(6),
    recovery_expires TIMESTAMP WITH TIME ZONE,
    fcm_token TEXT,
    ultimo_cambio_nombre TIMESTAMP WITH TIME ZONE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 7. razas
CREATE TABLE IF NOT EXISTS public.razas (
    id_raza UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_especie UUID NOT NULL REFERENCES public.especies(id_especie) ON DELETE CASCADE,
    nombre TEXT NOT NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 8. chats
CREATE TABLE IF NOT EXISTS public.chats (
    id_chat UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario_uno UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_usuario_dos UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    oculto_por_uno BOOLEAN DEFAULT false,
    oculto_por_dos BOOLEAN DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 9. limite_comparacion_usuarios
CREATE TABLE IF NOT EXISTS public.limite_comparacion_usuarios (
    id_limite_comparacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL UNIQUE REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    intentos_usados INT DEFAULT 0,
    intentos_maximos INT DEFAULT 3,
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 10. notificacions
CREATE TABLE IF NOT EXISTS public.notificacions (
    id_notificacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_actor UUID REFERENCES public.usuarios(id_usuario) ON DELETE SET NULL,
    tipo TEXT NOT NULL,
    mensaje TEXT NOT NULL,
    entidad_tipo TEXT,
    id_entidad UUID,
    leido BOOLEAN DEFAULT false,
    leido_en TIMESTAMP WITH TIME ZONE,
    esta_eliminado BOOLEAN NOT NULL DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 11. registro_moderacions
CREATE TABLE IF NOT EXISTS public.registro_moderacions (
    id_moderacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario_moderador UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    accion TEXT NOT NULL,
    tipo_objetivo TEXT NOT NULL,
    id_objetivo UUID NOT NULL,
    razon TEXT NOT NULL,
    dias_baneado BIGINT,
    tipo_restriccion TEXT,
    revertido BOOLEAN DEFAULT false,
    id_usuario_revertidor UUID REFERENCES public.usuarios(id_usuario) ON DELETE SET NULL,
    revertido_en TIMESTAMP WITH TIME ZONE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 12. solicitud_desbaneos
CREATE TABLE IF NOT EXISTS public.solicitud_desbaneos (
    id_solicitud_desbaneo UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    mensaje TEXT NOT NULL,
    imagenes TEXT[],
    estado TEXT DEFAULT 'pendiente',
    respuesta TEXT,
    id_usuario_moderador UUID REFERENCES public.usuarios(id_usuario) ON DELETE SET NULL,
    revisado_en TIMESTAMP WITH TIME ZONE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 13. usuario_bloqueados
CREATE TABLE IF NOT EXISTS public.usuario_bloqueados (
    id_usuario_bloqueado UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario_que_bloquea UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_usuario_que_es_bloqueado UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    razon TEXT,
    dias_baneado BIGINT,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 14. denuncia
CREATE TABLE IF NOT EXISTS public.denuncia (
    id_denuncia UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_denunciante UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    tipo_objetivo TEXT NOT NULL,
    id_objetivo UUID NOT NULL,
    motivo TEXT NOT NULL,
    descripcion TEXT,
    estado TEXT DEFAULT 'pendiente',
    revisado_en TIMESTAMP WITH TIME ZONE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 15. amistads
CREATE TABLE IF NOT EXISTS public.amistads (
    id_amistad UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_solicitante UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_receptor UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    estado TEXT DEFAULT 'pendiente',
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 16. intento_comparacions
CREATE TABLE IF NOT EXISTS public.intento_comparacions (
    id_intento_comparacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    imagen_subida VARCHAR NOT NULL,
    estado VARCHAR DEFAULT 'pendiente',
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ==========================================
-- 3. REPORTES Y MENSAJES (NIVEL 3)
-- ==========================================

-- 17. reporte_mascotas
CREATE TABLE IF NOT EXISTS public.reporte_mascotas (
    id_reporte_mascota UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_especie UUID REFERENCES public.especies(id_especie) ON DELETE SET NULL,
    id_raza UUID REFERENCES public.razas(id_raza) ON DELETE SET NULL,
    id_tamanio UUID REFERENCES public.tamanios(id_tamanio) ON DELETE SET NULL,
    id_pelaje UUID REFERENCES public.pelajes(id_pelaje) ON DELETE SET NULL,
    nombre TEXT,
    caracteristicas JSONB NOT NULL DEFAULT '{}'::jsonb,
    descripcion TEXT,
    estado BIGINT DEFAULT 2, -- 1=encontrado, 2=perdido, 3=avistado, 4=reunido, 5=adopcion
    latitud NUMERIC,
    longitud NUMERIC,
    radio NUMERIC,
    fecha_avistamiento TEXT,
    hora_avistamiento TEXT,
    esta_archivado BOOLEAN DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    ubicacion GEOGRAPHY(Point, 4326),
    departamento TEXT DEFAULT '',
    provincia TEXT DEFAULT '',
    distrito TEXT DEFAULT '',
    direccion TEXT,
    total_comentarios BIGINT DEFAULT 0,
    total_likes BIGINT DEFAULT 0,
    total_vistas BIGINT DEFAULT 0,
    id_chat UUID REFERENCES public.chats(id_chat) ON DELETE SET NULL,
    collar BOOLEAN DEFAULT false,
    collar_color TEXT,
    recompensa BOOLEAN DEFAULT false,
    monto_recompensa NUMERIC DEFAULT 0,
    eliminado INT DEFAULT 0,
    recordatorio_nivel INT NOT NULL DEFAULT 0,
    ultimo_recordatorio_en TIMESTAMP WITH TIME ZONE,
    historia_reencuentro TEXT DEFAULT '',
    foto_reencuentro TEXT DEFAULT '',
    reunido_en TIMESTAMP WITH TIME ZONE,
    reunido_con_ayuda_app BOOLEAN NOT NULL DEFAULT false,
    id_usuario_ayudante UUID REFERENCES public.usuarios(id_usuario) ON DELETE SET NULL,
    id_avistamiento_clave UUID REFERENCES public.avistamientos(id_avistamiento) ON DELETE SET NULL,
    id_organizacion UUID REFERENCES public.organizaciones(id_organizacion) ON DELETE SET NULL
);

-- refresh_tokens (sesiones persistentes con rotación)
CREATE TABLE IF NOT EXISTS public.refresh_tokens (
    id_refresh_token UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expira_en TIMESTAMP WITH TIME ZONE NOT NULL,
    revocado BOOLEAN NOT NULL DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- 18. mensajes
CREATE TABLE IF NOT EXISTS public.mensajes (
    id_mensaje UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_chat UUID NOT NULL REFERENCES public.chats(id_chat) ON DELETE CASCADE,
    id_remitente UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    contenido TEXT NOT NULL,
    tipo TEXT DEFAULT 'texto',
    id_reporte_mascota UUID REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE SET NULL,
    leido BOOLEAN DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ==========================================
-- 4. DEPENDENCIAS DE REPORTES (NIVEL 4)
-- ==========================================

-- 19. imagen_mascota
CREATE TABLE IF NOT EXISTS public.imagen_mascota (
    id_imagen_mascota UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    url TEXT NOT NULL,
    es_principal BOOLEAN DEFAULT false,
    embedding VECTOR(512),
    embedding_modelo TEXT,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 20. historial_reporte_mascota
CREATE TABLE IF NOT EXISTS public.historial_reporte_mascota (
    id_historial_reporte UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    snapshot JSONB,
    cambios JSONB,
    modificado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 21. comentario_reportes
CREATE TABLE IF NOT EXISTS public.comentario_reportes (
    id_comentario UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    id_comentario_padre UUID REFERENCES public.comentario_reportes(id_comentario) ON DELETE CASCADE,
    contenido TEXT NOT NULL,
    esta_eliminado BOOLEAN DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 22. like_reportes
CREATE TABLE IF NOT EXISTS public.like_reportes (
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (id_usuario, id_reporte_mascota)
);

-- 23. compartido_reportes
CREATE TABLE IF NOT EXISTS public.compartido_reportes (
    id_compartido UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT compartido_usuario_reporte_unique UNIQUE(id_usuario, id_reporte_mascota)
);

-- 24. colecciones
CREATE TABLE IF NOT EXISTS public.colecciones (
    id_coleccion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    nombre VARCHAR(100) NOT NULL,
    descripcion TEXT,
    es_privada BOOLEAN NOT NULL DEFAULT true,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT colecciones_usuario_nombre_unique UNIQUE(id_usuario, nombre)
);

CREATE INDEX IF NOT EXISTS idx_colecciones_id_usuario ON public.colecciones(id_usuario);

-- 25. guardado_reportes
CREATE TABLE IF NOT EXISTS public.guardado_reportes (
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    id_coleccion UUID REFERENCES public.colecciones(id_coleccion) ON DELETE SET NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (id_usuario, id_reporte_mascota)
);

CREATE INDEX IF NOT EXISTS idx_guardado_reportes_id_usuario ON public.guardado_reportes(id_usuario);
CREATE INDEX IF NOT EXISTS idx_guardado_reportes_id_coleccion ON public.guardado_reportes(id_coleccion);

-- 25. coincidencia_comparacions
CREATE TABLE IF NOT EXISTS public.coincidencia_comparacions (
    id_coincidencia UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_intento UUID NOT NULL REFERENCES public.intento_comparacions(id_intento_comparacion) ON DELETE CASCADE,
    id_reporte_mascota_coincidente UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    puntaje_similitud DOUBLE PRECISION,
    revisado_por_usuario BOOLEAN DEFAULT false,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 26. avistamientos
CREATE TABLE IF NOT EXISTS public.avistamientos (
    id_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    id_usuario_informante UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    latitud NUMERIC,
    longitud NUMERIC,
    radio NUMERIC,
    fecha_avistamiento TEXT,
    hora_avistamiento TEXT,
    ubicacion TEXT,
    descripcion TEXT,
    estado INT DEFAULT 2, -- 1=aceptado, 2=pendiente, 3=rechazado
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ==========================================
-- 5. DEPENDENCIAS FINALES (NIVEL 5)
-- ==========================================

-- 27. imagen_avistamientos
CREATE TABLE IF NOT EXISTS public.imagen_avistamientos (
    id_imagen_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_avistamiento UUID NOT NULL REFERENCES public.avistamientos(id_avistamiento) ON DELETE CASCADE,
    url TEXT NOT NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 28. imagen_comentarios
CREATE TABLE IF NOT EXISTS public.imagen_comentarios (
    id_imagen_comentario UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_comentario UUID NOT NULL REFERENCES public.comentario_reportes(id_comentario) ON DELETE CASCADE,
    url TEXT NOT NULL,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 29. like_comentarios
CREATE TABLE IF NOT EXISTS public.like_comentarios (
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_comentario UUID NOT NULL REFERENCES public.comentario_reportes(id_comentario) ON DELETE CASCADE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (id_usuario, id_comentario)
);

-- 30. reporte_vistas_diarias
CREATE TABLE IF NOT EXISTS public.reporte_vistas_diarias (
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    fecha DATE NOT NULL DEFAULT CURRENT_DATE,
    total_vistas BIGINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id_reporte_mascota, fecha)
);

CREATE INDEX IF NOT EXISTS idx_reporte_vistas_diarias_fecha ON public.reporte_vistas_diarias(fecha);

-- ============================================================================
-- MÓDULO DE ORGANIZACIONES ALIADAS (VETERINARIAS, ALBERGUES, COLECTIVOS) Y EVENTOS
-- ============================================================================
CREATE TABLE IF NOT EXISTS public.organizaciones (
  id_organizacion    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  id_usuario_creador uuid NOT NULL REFERENCES public.usuarios(id_usuario),
  tipo               varchar(20) NOT NULL, -- veterinaria | albergue | rescatista
  nombre             varchar(150) NOT NULL,
  slug               varchar(160) NOT NULL UNIQUE,
  descripcion        text NOT NULL DEFAULT '',
  logo_url           text NOT NULL DEFAULT '',
  portada_url        text NOT NULL DEFAULT '',
  ruc                varchar(20) NOT NULL DEFAULT '',
  whatsapp           varchar(30) NOT NULL DEFAULT '',
  email_contacto     varchar(150) NOT NULL DEFAULT '',
  red_social_url     text NOT NULL DEFAULT '',
  actividades        jsonb NOT NULL DEFAULT '[]'::jsonb,
  horarios           jsonb NOT NULL DEFAULT '{}'::jsonb,
  departamento       varchar(100) NOT NULL DEFAULT '',
  provincia          varchar(100) NOT NULL DEFAULT '',
  distrito           varchar(100) NOT NULL DEFAULT '',
  ubicacion_texto    varchar(200) NOT NULL DEFAULT '',
  direccion          varchar(250) NOT NULL DEFAULT '',
  latitud            numeric,
  longitud           numeric,
  ubicacion          geography(Point, 4326),
  estado             varchar(20) NOT NULL DEFAULT 'pendiente', -- pendiente | aprobado | rechazado | suspendido
  verificada         boolean NOT NULL DEFAULT false,
  motivo_rechazo     text NOT NULL DEFAULT '',
  revisado_por       uuid REFERENCES public.usuarios(id_usuario) ON DELETE SET NULL,
  revisado_en        timestamptz,
  creado_en          timestamptz NOT NULL DEFAULT now(),
  actualizado_en     timestamptz NOT NULL DEFAULT now(),
  eliminado          integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_organizaciones_estado ON public.organizaciones(estado) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_organizaciones_creador ON public.organizaciones(id_usuario_creador) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_organizaciones_ubicacion ON public.organizaciones USING GIST (ubicacion);

CREATE TABLE IF NOT EXISTS public.organizacion_miembros (
  id_organizacion uuid NOT NULL REFERENCES public.organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario      uuid NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
  rol             varchar(20) NOT NULL DEFAULT 'editor', -- owner | admin | editor
  creado_en       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (id_organizacion, id_usuario)
);
CREATE INDEX IF NOT EXISTS idx_org_miembros_usuario ON public.organizacion_miembros(id_usuario);

CREATE TABLE IF NOT EXISTS public.organizacion_invitaciones (
  id_invitacion   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  id_organizacion uuid NOT NULL REFERENCES public.organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario      uuid NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
  invitado_por    uuid NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
  rol             varchar(20) NOT NULL DEFAULT 'editor', -- admin | editor
  estado          varchar(20) NOT NULL DEFAULT 'pendiente', -- pendiente | aceptada | rechazada | cancelada
  creado_en       timestamptz NOT NULL DEFAULT now(),
  respondido_en   timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS ux_org_invitaciones_pendiente ON public.organizacion_invitaciones(id_organizacion, id_usuario) WHERE estado = 'pendiente';
CREATE INDEX IF NOT EXISTS idx_org_invitaciones_usuario_pendiente ON public.organizacion_invitaciones(id_usuario, creado_en DESC) WHERE estado = 'pendiente';
CREATE INDEX IF NOT EXISTS idx_org_invitaciones_org_pendiente ON public.organizacion_invitaciones(id_organizacion, creado_en DESC) WHERE estado = 'pendiente';

CREATE TABLE IF NOT EXISTS public.eventos_organizacion (
  id_evento          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  id_organizacion    uuid NOT NULL REFERENCES public.organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario_autor   uuid NOT NULL REFERENCES public.usuarios(id_usuario),
  tipo               varchar(30) NOT NULL, -- esterilizacion | vacunacion | caritativo | adopcion | otro
  titulo             varchar(160) NOT NULL,
  descripcion        text NOT NULL DEFAULT '',
  imagen_url         text NOT NULL DEFAULT '',
  fecha_inicio       timestamptz NOT NULL,
  fecha_fin          timestamptz,
  es_gratuito        boolean NOT NULL DEFAULT true,
  costo_referencial  numeric NOT NULL DEFAULT 0,
  cupos_totales      integer,
  url_inscripcion    text NOT NULL DEFAULT '',
  whatsapp_info      varchar(30) NOT NULL DEFAULT '',
  direccion          varchar(250) NOT NULL DEFAULT '',
  departamento       varchar(100) NOT NULL DEFAULT '',
  distrito           varchar(100) NOT NULL DEFAULT '',
  latitud            numeric,
  longitud           numeric,
  ubicacion          geography(Point, 4326),
  estado             varchar(20) NOT NULL DEFAULT 'publicado', -- borrador | publicado | finalizado | cancelado
  editado_en         timestamptz,
  creado_en          timestamptz NOT NULL DEFAULT now(),
  actualizado_en     timestamptz NOT NULL DEFAULT now(),
  eliminado          integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_eventos_org_fecha ON public.eventos_organizacion(fecha_inicio) WHERE estado = 'publicado' AND eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_eventos_org_org_fecha ON public.eventos_organizacion(id_organizacion, fecha_inicio) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_eventos_org_geo ON public.eventos_organizacion USING GIST (ubicacion);

CREATE TABLE IF NOT EXISTS public.historial_eventos_organizacion (
  id_historial_evento uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  id_evento           uuid NOT NULL REFERENCES public.eventos_organizacion(id_evento) ON DELETE CASCADE,
  id_usuario          uuid NOT NULL REFERENCES public.usuarios(id_usuario),
  origen              varchar(20) NOT NULL DEFAULT 'organizacion', -- organizacion | moderacion
  accion              varchar(20) NOT NULL, -- creado | editado | estado | eliminado
  cambios             jsonb NOT NULL DEFAULT '{}'::jsonb,
  creado_en           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_historial_eventos_evento ON public.historial_eventos_organizacion(id_evento, creado_en DESC);

-- Índices compuestos de rendimiento (sincronizados con cmd/api/main.go)
CREATE INDEX IF NOT EXISTS idx_compartido_reportes_usuario_creado ON public.compartido_reportes(id_usuario, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_compartido_reportes_reporte ON public.compartido_reportes(id_reporte_mascota);
CREATE INDEX IF NOT EXISTS idx_guardado_reportes_coleccion_creado ON public.guardado_reportes(id_coleccion, creado_en DESC) WHERE id_coleccion IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_imagen_mascota_reporte_principal ON public.imagen_mascota(id_reporte_mascota, es_principal DESC, creado_en ASC);
CREATE INDEX IF NOT EXISTS idx_avistamientos_reporte_creado ON public.avistamientos(id_reporte_mascota, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_denuncia_estado_creado ON public.denuncia(estado, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_denuncia_objetivo ON public.denuncia(tipo_objetivo, id_objetivo);
CREATE INDEX IF NOT EXISTS idx_registro_moderacions_objetivo ON public.registro_moderacions(tipo_objetivo, id_objetivo, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_registro_usos_usuario_creado ON public.registro_usos(id_usuario, creado_en DESC);
CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_org ON public.reporte_mascotas(id_organizacion, creado_en DESC) WHERE id_organizacion IS NOT NULL AND eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_ubicacion_gist ON public.reporte_mascotas USING GIST (ubicacion) WHERE eliminado = 0 AND esta_archivado = false;
CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_ubicacion_texto ON public.reporte_mascotas(departamento, provincia, distrito) WHERE eliminado = 0 AND esta_archivado = false;
CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_recordatorio ON public.reporte_mascotas(estado, recordatorio_nivel, creado_en) WHERE eliminado = 0 AND esta_archivado = false AND estado IN (1, 2, 3);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_usuario ON public.refresh_tokens(id_usuario) WHERE revocado = false;
