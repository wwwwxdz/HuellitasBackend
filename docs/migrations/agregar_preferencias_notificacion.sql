-- Migración: Preferencias de notificación por usuario e índice espacial GIST para alertas cercanas

-- 1. Columna JSONB para preferencias de notificaciones y filtros del mapa de cobertura
ALTER TABLE public.usuarios
    ADD COLUMN IF NOT EXISTS preferencias_notificacion JSONB NOT NULL DEFAULT '{}'::jsonb;

-- 2. Índice espacial GIST parcial para acelerar ST_DWithin en alertas cercanas
CREATE INDEX IF NOT EXISTS idx_usuarios_ubicacion_gist
    ON public.usuarios USING GIST (ubicacion)
    WHERE ubicacion IS NOT NULL
      AND radio IS NOT NULL
      AND radio > 0
      AND esta_baneado = false;
