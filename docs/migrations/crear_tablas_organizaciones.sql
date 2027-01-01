-- Migración: Módulo de Organizaciones Aliadas (Veterinarias, Albergues, Colectivos) y Eventos
-- Fecha: 2026-12-31

CREATE TABLE IF NOT EXISTS organizaciones (
  id_organizacion    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_usuario_creador UUID NOT NULL REFERENCES usuarios(id_usuario),
  tipo               VARCHAR(20) NOT NULL, -- 'veterinaria' | 'albergue' | 'rescatista'
  nombre             VARCHAR(150) NOT NULL,
  slug               VARCHAR(160) NOT NULL UNIQUE,
  descripcion        TEXT NOT NULL DEFAULT '',
  logo_url           TEXT NOT NULL DEFAULT '',
  portada_url        TEXT NOT NULL DEFAULT '',
  ruc                VARCHAR(20) NOT NULL DEFAULT '',
  whatsapp           VARCHAR(30) NOT NULL DEFAULT '',
  email_contacto     VARCHAR(150) NOT NULL DEFAULT '',
  red_social_url     TEXT NOT NULL DEFAULT '',
  actividades        JSONB NOT NULL DEFAULT '[]'::jsonb,
  horarios           JSONB NOT NULL DEFAULT '{}'::jsonb,
  departamento       VARCHAR(100) NOT NULL DEFAULT '',
  provincia          VARCHAR(100) NOT NULL DEFAULT '',
  distrito           VARCHAR(100) NOT NULL DEFAULT '',
  ubicacion_texto    VARCHAR(200) NOT NULL DEFAULT '',
  direccion          VARCHAR(250) NOT NULL DEFAULT '',
  latitud            NUMERIC,
  longitud           NUMERIC,
  ubicacion          GEOGRAPHY(Point, 4326),
  estado             VARCHAR(20) NOT NULL DEFAULT 'pendiente', -- pendiente | aprobado | rechazado | suspendido
  verificada         BOOLEAN NOT NULL DEFAULT FALSE,
  motivo_rechazo     TEXT NOT NULL DEFAULT '',
  revisado_por       UUID REFERENCES usuarios(id_usuario) ON DELETE SET NULL,
  revisado_en        TIMESTAMPTZ,
  creado_en          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  actualizado_en     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  eliminado          INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_organizaciones_estado
  ON organizaciones (estado) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_organizaciones_creador
  ON organizaciones (id_usuario_creador) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_organizaciones_ubicacion
  ON organizaciones USING GIST (ubicacion);

CREATE TABLE IF NOT EXISTS organizacion_miembros (
  id_organizacion UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario      UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
  rol             VARCHAR(20) NOT NULL DEFAULT 'editor', -- 'owner' | 'admin' | 'editor'
  creado_en       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (id_organizacion, id_usuario)
);

CREATE INDEX IF NOT EXISTS idx_org_miembros_usuario
  ON organizacion_miembros (id_usuario);

CREATE TABLE IF NOT EXISTS eventos_organizacion (
  id_evento          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_organizacion    UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario_autor   UUID NOT NULL REFERENCES usuarios(id_usuario),
  tipo               VARCHAR(30) NOT NULL, -- 'esterilizacion' | 'vacunacion' | 'caritativo' | 'adopcion' | 'otro'
  titulo             VARCHAR(160) NOT NULL,
  descripcion        TEXT NOT NULL DEFAULT '',
  imagen_url         TEXT NOT NULL DEFAULT '',
  fecha_inicio       TIMESTAMPTZ NOT NULL,
  fecha_fin          TIMESTAMPTZ,
  es_gratuito        BOOLEAN NOT NULL DEFAULT TRUE,
  costo_referencial  NUMERIC NOT NULL DEFAULT 0,
  cupos_totales      INT,
  url_inscripcion    TEXT NOT NULL DEFAULT '',
  whatsapp_info      VARCHAR(30) NOT NULL DEFAULT '',
  direccion          VARCHAR(250) NOT NULL DEFAULT '',
  departamento       VARCHAR(100) NOT NULL DEFAULT '',
  distrito           VARCHAR(100) NOT NULL DEFAULT '',
  latitud            NUMERIC,
  longitud           NUMERIC,
  ubicacion          GEOGRAPHY(Point, 4326),
  estado             VARCHAR(20) NOT NULL DEFAULT 'publicado', -- borrador | publicado | finalizado | cancelado
  editado_en         TIMESTAMPTZ,
  creado_en          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  actualizado_en     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  eliminado          INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_eventos_org_fecha
  ON eventos_organizacion (fecha_inicio) WHERE estado = 'publicado' AND eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_eventos_org_org_fecha
  ON eventos_organizacion (id_organizacion, fecha_inicio) WHERE eliminado = 0;
CREATE INDEX IF NOT EXISTS idx_eventos_org_geo
  ON eventos_organizacion USING GIST (ubicacion);

CREATE TABLE IF NOT EXISTS historial_eventos_organizacion (
  id_historial_evento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_evento           UUID NOT NULL REFERENCES eventos_organizacion(id_evento) ON DELETE CASCADE,
  id_usuario          UUID NOT NULL REFERENCES usuarios(id_usuario),
  origen              VARCHAR(20) NOT NULL DEFAULT 'organizacion', -- 'organizacion' | 'moderacion'
  accion              VARCHAR(20) NOT NULL, -- 'creado' | 'editado' | 'estado' | 'eliminado'
  cambios             JSONB NOT NULL DEFAULT '{}'::jsonb,
  creado_en           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_historial_eventos_evento
  ON historial_eventos_organizacion (id_evento, creado_en DESC);
