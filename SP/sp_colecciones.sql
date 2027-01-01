-- ==========================================
-- MÓDULO DE COLECCIONES (1 SOLO VIAJE)
-- ==========================================

-- OBTENER COLECCIONES CON METADATA: Retorna colecciones + conteo de reportes activos +
-- imagen de portada más reciente en una sola consulta (elimina 3 viajes separados).
DROP FUNCTION IF EXISTS fn_obtener_colecciones_usuario(uuid, boolean, uuid);
CREATE OR REPLACE FUNCTION fn_obtener_colecciones_usuario(
    p_id_usuario UUID DEFAULT NULL,
    p_incluir_privadas BOOLEAN DEFAULT true,
    p_id_coleccion UUID DEFAULT NULL
)
RETURNS TABLE (
    id_coleccion UUID,
    id_usuario UUID,
    nombre VARCHAR(100),
    descripcion TEXT,
    es_privada BOOLEAN,
    creado_en TIMESTAMPTZ,
    actualizado_en TIMESTAMPTZ,
    total_reportes BIGINT,
    portada_url TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        c.id_coleccion,
        c.id_usuario,
        c.nombre,
        COALESCE(c.descripcion, '')::TEXT,
        c.es_privada,
        c.creado_en,
        c.actualizado_en,
        COALESCE(cnt.total, 0)::BIGINT AS total_reportes,
        COALESCE(cov.url, '')::TEXT AS portada_url
    FROM colecciones c
    LEFT JOIN LATERAL (
        SELECT COUNT(*) AS total
        FROM guardado_reportes gr
        JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
        WHERE gr.id_coleccion = c.id_coleccion
          AND rm.eliminado = 0
          AND rm.esta_archivado = false
    ) cnt ON true
    LEFT JOIN LATERAL (
        SELECT im.url
        FROM guardado_reportes gr
        JOIN reporte_mascotas rm ON rm.id_reporte_mascota = gr.id_reporte_mascota
        JOIN imagen_mascota im ON im.id_reporte_mascota = gr.id_reporte_mascota
        WHERE gr.id_coleccion = c.id_coleccion
          AND rm.eliminado = 0
          AND rm.esta_archivado = false
          AND im.url <> ''
        ORDER BY gr.creado_en DESC, im.es_principal DESC, im.creado_en ASC
        LIMIT 1
    ) cov ON true
    WHERE (p_id_coleccion IS NULL OR c.id_coleccion = p_id_coleccion)
      AND (p_id_usuario IS NULL OR c.id_usuario = p_id_usuario)
      AND (p_incluir_privadas = true OR c.es_privada = false)
    ORDER BY c.actualizado_en DESC;
END;
$$ LANGUAGE plpgsql;
