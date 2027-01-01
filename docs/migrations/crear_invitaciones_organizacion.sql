-- Migración: Invitaciones de Miembros para Organizaciones Aliadas (Flujo B con aceptación)
-- Fecha: 2026-12-31

CREATE TABLE IF NOT EXISTS organizacion_invitaciones (
  id_invitacion   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  id_organizacion UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
  id_usuario      UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
  invitado_por    UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
  rol             VARCHAR(20) NOT NULL DEFAULT 'editor', -- 'admin' | 'editor'
  estado          VARCHAR(20) NOT NULL DEFAULT 'pendiente', -- 'pendiente' | 'aceptada' | 'rechazada' | 'cancelada'
  creado_en       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  respondido_en   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_org_invitaciones_pendiente
  ON organizacion_invitaciones (id_organizacion, id_usuario)
  WHERE estado = 'pendiente';

CREATE INDEX IF NOT EXISTS idx_org_invitaciones_usuario_pendiente
  ON organizacion_invitaciones (id_usuario, creado_en DESC)
  WHERE estado = 'pendiente';

CREATE INDEX IF NOT EXISTS idx_org_invitaciones_org_pendiente
  ON organizacion_invitaciones (id_organizacion, creado_en DESC)
  WHERE estado = 'pendiente';
