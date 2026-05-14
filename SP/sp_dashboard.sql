-- ==========================================
-- 7. MÓDULO DE DASHBOARD Y ESTADÍSTICAS (ADMIN)
-- ==========================================

-- RESUMEN DASHBOARD: Retorna todas las métricas clave en una sola llamada
DROP FUNCTION IF EXISTS fn_obtener_resumen_dashboard();
CREATE OR REPLACE FUNCTION fn_obtener_resumen_dashboard()
RETURNS TABLE (
    total_usuarios BIGINT,
    usuarios_activos_24h BIGINT,
    total_reportes BIGINT,
    reportes_hoy BIGINT,
    mascotas_reunidas BIGINT,
    especies_populares JSONB,
    reportes_por_estado JSONB
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        (SELECT COUNT(*) FROM usuarios) as total_usuarios,
        (SELECT COUNT(*) FROM usuarios WHERE ultimo_ping > NOW() - INTERVAL '24 hours') as usuarios_activos_24h,
        (SELECT COUNT(*) FROM reporte_mascotas WHERE esta_archivado = false) as total_reportes,
        (SELECT COUNT(*) FROM reporte_mascotas WHERE creado_en > NOW() - INTERVAL '24 hours') as reportes_hoy,
        (SELECT COUNT(*) FROM reporte_mascotas WHERE estado = 4) as mascotas_reunidas, -- 4 = REUNIDO
        (
            SELECT jsonb_object_agg(COALESCE(e.nombre, 'Desconocido'), count)
            FROM (
                SELECT id_especie, COUNT(*) as count 
                FROM reporte_mascotas 
                GROUP BY id_especie
            ) sub
            LEFT JOIN especies e ON sub.id_especie = e.id_especie
        ) as especies_populares,
        (
            SELECT jsonb_build_object(
                'perdidos', COUNT(*) FILTER (WHERE estado = 2),
                'encontrados', COUNT(*) FILTER (WHERE estado = 1),
                'avistados', COUNT(*) FILTER (WHERE estado = 3),
                'reunidos', COUNT(*) FILTER (WHERE estado = 4)
            )
            FROM reporte_mascotas
        ) as reportes_por_estado;
END;
$$ LANGUAGE plpgsql;
