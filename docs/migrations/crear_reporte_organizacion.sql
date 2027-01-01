-- Migración: Soporte de reportes y adopciones publicados a nombre de una Organización Aliada
-- Fecha: 2026-12-31

ALTER TABLE reporte_mascotas
  ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_org
  ON reporte_mascotas (id_organizacion, creado_en DESC)
  WHERE id_organizacion IS NOT NULL AND eliminado = 0;
