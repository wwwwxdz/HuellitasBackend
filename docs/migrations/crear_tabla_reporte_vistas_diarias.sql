-- ========================================================
-- Migración: Tabla reporte_vistas_diarias y columna total_vistas
-- Huellitas al Rescate - Ranking y Analytics Eficiente
-- ========================================================

-- 1. Asegurar columna total_vistas en reporte_mascotas
ALTER TABLE IF EXISTS public.reporte_mascotas 
ADD COLUMN IF NOT EXISTS total_vistas BIGINT DEFAULT 0;

-- 2. Crear tabla de agregación diaria para tracking de vistas (Daily Rollup)
CREATE TABLE IF NOT EXISTS public.reporte_vistas_diarias (
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    fecha DATE NOT NULL DEFAULT CURRENT_DATE,
    total_vistas BIGINT NOT NULL DEFAULT 1,
    PRIMARY KEY (id_reporte_mascota, fecha)
);

-- 3. Índice para optimizar consultas de ranking por fecha
CREATE INDEX IF NOT EXISTS idx_reporte_vistas_diarias_fecha 
ON public.reporte_vistas_diarias(fecha);

-- 4. Función atómica para registrar una vista
CREATE OR REPLACE FUNCTION fn_registrar_vista_reporte(p_id_reporte UUID)
RETURNS BIGINT AS $$
DECLARE
    v_total BIGINT;
BEGIN
    -- Insertar o incrementar vista del día
    INSERT INTO reporte_vistas_diarias (id_reporte_mascota, fecha, total_vistas)
    VALUES (p_id_reporte, CURRENT_DATE, 1)
    ON CONFLICT (id_reporte_mascota, fecha)
    DO UPDATE SET total_vistas = reporte_vistas_diarias.total_vistas + 1;

    -- Incrementar contador global en reporte_mascotas
    UPDATE reporte_mascotas
    SET total_vistas = COALESCE(total_vistas, 0) + 1
    WHERE id_reporte_mascota = p_id_reporte
    RETURNING total_vistas INTO v_total;

    RETURN COALESCE(v_total, 1);
END;
$$ LANGUAGE plpgsql;
