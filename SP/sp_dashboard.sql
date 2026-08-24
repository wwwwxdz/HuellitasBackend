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
                'reunidos', COUNT(*) FILTER (WHERE estado = 4),
                'adopciones', COUNT(*) FILTER (WHERE estado = 5)
            )
            FROM reporte_mascotas
        ) as reportes_por_estado;
END;
$$ LANGUAGE plpgsql;

-- BÚSQUEDA DE USUARIOS (ADMIN): Con paginación, filtros y conteo total en una sola consulta
DROP FUNCTION IF EXISTS fn_buscar_usuarios_admin(text, text, text, timestamptz, timestamptz, int, int);
CREATE OR REPLACE FUNCTION fn_buscar_usuarios_admin(
    p_search TEXT DEFAULT NULL,
    p_rol_slug TEXT DEFAULT NULL,
    p_estado TEXT DEFAULT NULL,
    p_start_date TIMESTAMPTZ DEFAULT NULL,
    p_end_date TIMESTAMPTZ DEFAULT NULL,
    p_limit INT DEFAULT 10,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    total_count BIGINT,
    id_usuario UUID,
    nombre TEXT,
    email TEXT,
    telefono TEXT,
    foto_perfil TEXT,
    esta_baneado BOOLEAN,
    creado_en TIMESTAMPTZ,
    ultimo_ping TIMESTAMPTZ,
    rol_nombre TEXT,
    rol_slug TEXT
) AS $$
DECLARE
    v_total BIGINT;
    v_threshold TIMESTAMPTZ := NOW() - INTERVAL '90 seconds';
BEGIN
    -- 1. Calculamos el total con los mismos filtros
    SELECT COUNT(*) INTO v_total
    FROM usuarios u
    LEFT JOIN roles r ON u.id_role = r.id_role
    WHERE 
        (p_search IS NULL OR u.nombre ILIKE '%' || p_search || '%' OR u.email ILIKE '%' || p_search || '%')
        AND (p_rol_slug IS NULL OR r.slug = p_rol_slug)
        AND (
            p_estado IS NULL 
            OR (p_estado = 'BANEADO' AND u.esta_baneado = true)
            OR (p_estado = 'ONLINE' AND u.ultimo_ping >= v_threshold)
            OR (p_estado = 'OFFLINE' AND (u.ultimo_ping < v_threshold OR u.ultimo_ping IS NULL))
        )
        AND (p_start_date IS NULL OR u.creado_en >= p_start_date)
        AND (p_end_date IS NULL OR u.creado_en <= p_end_date);

    -- 2. Retornamos la data paginada
    RETURN QUERY
    SELECT 
        v_total,
        u.id_usuario,
        u.nombre,
        u.email,
        u.telefono,
        u.foto_perfil,
        u.esta_baneado,
        u.creado_en,
        u.ultimo_ping,
        r.nombre,
        r.slug
    FROM usuarios u
    LEFT JOIN roles r ON u.id_role = r.id_role
    WHERE 
        (p_search IS NULL OR u.nombre ILIKE '%' || p_search || '%' OR u.email ILIKE '%' || p_search || '%')
        AND (p_rol_slug IS NULL OR r.slug = p_rol_slug)
        AND (
            p_estado IS NULL 
            OR (p_estado = 'BANEADO' AND u.esta_baneado = true)
            OR (p_estado = 'ONLINE' AND u.ultimo_ping >= v_threshold)
            OR (p_estado = 'OFFLINE' AND (u.ultimo_ping < v_threshold OR u.ultimo_ping IS NULL))
        )
        AND (p_start_date IS NULL OR u.creado_en >= p_start_date)
        AND (p_end_date IS NULL OR u.creado_en <= p_end_date)
    ORDER BY u.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- OBTENER ESTADÍSTICAS DASHBOARD (ADMIN): Retorna un objeto JSONB consolidado con todas las estadísticas
DROP FUNCTION IF EXISTS fn_obtener_estadisticas_dashboard();
CREATE OR REPLACE FUNCTION fn_obtener_estadisticas_dashboard()
RETURNS jsonb SECURITY DEFINER AS $$
DECLARE
    v_total_usuarios bigint;
    v_usuarios_activos_24h bigint;
    v_total_reportes bigint;
    v_reportes_hoy bigint;
    v_mascotas_reunidas bigint;
    v_especies_populares jsonb;
    v_reportes_por_estado jsonb;
    v_resultado jsonb;
BEGIN
    -- 1. Métricas básicas de usuarios
    SELECT COUNT(*) INTO v_total_usuarios FROM usuarios;
    SELECT COUNT(*) INTO v_usuarios_activos_24h FROM usuarios WHERE ultimo_ping >= (NOW() - INTERVAL '24 hours');

    -- 2. Métricas básicas de reportes (excluyendo eliminados)
    SELECT COUNT(*) INTO v_total_reportes FROM reporte_mascotas WHERE eliminado = 0;
    SELECT COUNT(*) INTO v_reportes_hoy FROM reporte_mascotas WHERE creado_en >= NOW()::date AND eliminado = 0;
    SELECT COUNT(*) INTO v_mascotas_reunidas FROM reporte_mascotas WHERE estado = 4 AND eliminado = 0; -- 4 = reunido

    -- 3. Especies más reportadas (agrupamiento dinámico)
    SELECT jsonb_object_agg(e.nombre, t.total) INTO v_especies_populares
    FROM (
        SELECT r.id_especie, COUNT(*) as total
        FROM reporte_mascotas r
        WHERE r.eliminado = 0
        GROUP BY r.id_especie
    ) t
    JOIN especies e ON e.id_especie = t.id_especie;

    -- 4. Reportes agrupados por estado
    -- 1=encontrado, 2=perdido, 3=avistado, 4=reunido, 5=adopcion
    SELECT jsonb_build_object(
        'encontrados', COALESCE(SUM(CASE WHEN estado = 1 THEN 1 ELSE 0 END), 0),
        'perdidos', COALESCE(SUM(CASE WHEN estado = 2 THEN 1 ELSE 0 END), 0),
        'avistados', COALESCE(SUM(CASE WHEN estado = 3 THEN 1 ELSE 0 END), 0),
        'reunidos', COALESCE(SUM(CASE WHEN estado = 4 THEN 1 ELSE 0 END), 0),
        'adopciones', COALESCE(SUM(CASE WHEN estado = 5 THEN 1 ELSE 0 END), 0)
    ) INTO v_reportes_por_estado
    FROM reporte_mascotas
    WHERE eliminado = 0;

    -- Consolidación del JSON
    v_resultado := jsonb_build_object(
        'TotalUsuarios', v_total_usuarios,
        'UsuariosActivos24h', v_usuarios_activos_24h,
        'TotalReportes', v_total_reportes,
        'ReportesHoy', v_reportes_hoy,
        'MascotasReunidas', v_mascotas_reunidas,
        'EspeciesPopulares', COALESCE(v_especies_populares, '{}'::jsonb),
        'ReportesPorEstado', v_reportes_por_estado
    );

    RETURN v_resultado;
END;
$$ LANGUAGE plpgsql;

