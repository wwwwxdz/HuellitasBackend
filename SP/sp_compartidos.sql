-- ==========================================
-- MÓDULO DE COMPARTIDOS (SIN N+1)
-- ==========================================

-- OBTENER COMPARTIDOS DE UN USUARIO: Retorna reportes compartidos activos con sus conteos
-- de likes, comentarios y estado de like en 1 solo viaje (elimina N+1 de 3 queries por reporte).
DROP FUNCTION IF EXISTS fn_obtener_compartidos_usuario(uuid);
CREATE OR REPLACE FUNCTION fn_obtener_compartidos_usuario(p_id_usuario UUID)
RETURNS TABLE (
    id_usuario UUID,
    id_reporte_mascota UUID,
    creado_en TIMESTAMPTZ,
    calc_likes INT,
    calc_comentarios INT,
    liked_por_usuario BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        cr.id_usuario,
        cr.id_reporte_mascota,
        cr.creado_en,
        COALESCE(rm.total_likes, 0)::INT AS calc_likes,
        COALESCE(rm.total_comentarios, 0)::INT AS calc_comentarios,
        EXISTS (
            SELECT 1
            FROM like_reportes lr
            WHERE lr.id_reporte_mascota = cr.id_reporte_mascota
              AND lr.id_usuario = p_id_usuario
              AND lr.id_organizacion IS NULL
        ) AS liked_por_usuario
    FROM compartido_reportes cr
    JOIN reporte_mascotas rm ON rm.id_reporte_mascota = cr.id_reporte_mascota
    WHERE cr.id_usuario = p_id_usuario
      AND rm.eliminado = 0
      AND rm.esta_archivado = false
    ORDER BY cr.creado_en DESC;
END;
$$ LANGUAGE plpgsql;
