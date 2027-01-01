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
    rol_slug TEXT,
    dni_verificado BOOLEAN,
    is_verificado BOOLEAN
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
        r.slug,
        COALESCE(u.dni_verificado, false),
        COALESCE(u.is_verificado, false)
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

    -- Métricas de Impacto y Rescate (MTTR, Mediana, P90, Tasa de Éxito, Tendencias)
    v_rep_30d bigint;
    v_rep_prev30d bigint;
    v_rep_trend numeric := 0;
    v_reu_30d bigint;
    v_reu_prev30d bigint;
    v_reu_trend numeric := 0;
    v_tasa_exito numeric := 0;
    v_tasa_exito_prev numeric := 0;
    v_tasa_trend numeric := 0;
    v_mttr_mediana numeric := 0;
    v_mttr_promedio numeric := 0;
    v_mttr_p90 numeric := 0;
    v_mttr_mediana_prev numeric := 0;
    v_mttr_trend numeric := 0;
    v_impacto_rescate jsonb;
BEGIN
    -- 1. Métricas de usuarios en 1 solo scan
    SELECT
        COUNT(*),
        COUNT(*) FILTER (WHERE ultimo_ping >= (NOW() - INTERVAL '24 hours'))
    INTO v_total_usuarios, v_usuarios_activos_24h
    FROM usuarios;

    -- 2. Métricas de reportes, estados y periodos 30d/60d en 1 solo scan sobre reporte_mascotas
    SELECT
        COUNT(*),
        COUNT(*) FILTER (WHERE creado_en >= NOW()::date),
        COUNT(*) FILTER (WHERE estado = 4),
        jsonb_build_object(
            'encontrados', COUNT(*) FILTER (WHERE estado = 1),
            'perdidos',    COUNT(*) FILTER (WHERE estado = 2),
            'avistados',   COUNT(*) FILTER (WHERE estado = 3),
            'reunidos',    COUNT(*) FILTER (WHERE estado = 4),
            'adopciones',  COUNT(*) FILTER (WHERE estado = 5)
        ),
        COUNT(*) FILTER (WHERE creado_en >= (NOW() - INTERVAL '30 days')),
        COUNT(*) FILTER (WHERE creado_en >= (NOW() - INTERVAL '60 days') AND creado_en < (NOW() - INTERVAL '30 days')),
        COUNT(*) FILTER (WHERE estado = 4 AND actualizado_en >= (NOW() - INTERVAL '30 days')),
        COUNT(*) FILTER (WHERE estado = 4 AND actualizado_en >= (NOW() - INTERVAL '60 days') AND actualizado_en < (NOW() - INTERVAL '30 days'))
    INTO
        v_total_reportes,
        v_reportes_hoy,
        v_mascotas_reunidas,
        v_reportes_por_estado,
        v_rep_30d,
        v_rep_prev30d,
        v_reu_30d,
        v_reu_prev30d
    FROM reporte_mascotas
    WHERE eliminado = 0;

    -- 3. Especies más reportadas (agrupamiento dinámico)
    SELECT jsonb_object_agg(e.nombre, t.total) INTO v_especies_populares
    FROM (
        SELECT r.id_especie, COUNT(*) as total
        FROM reporte_mascotas r
        WHERE r.eliminado = 0
        GROUP BY r.id_especie
    ) t
    JOIN especies e ON e.id_especie = t.id_especie;

    -- 4. Tendencias 30d vs 30d previos
    IF v_rep_prev30d > 0 THEN
        v_rep_trend := ROUND(((v_rep_30d - v_rep_prev30d)::numeric / v_rep_prev30d) * 100.0, 1);
    ELSE
        v_rep_trend := 0;
    END IF;

    IF v_reu_prev30d > 0 THEN
        v_reu_trend := ROUND(((v_reu_30d - v_reu_prev30d)::numeric / v_reu_prev30d) * 100.0, 1);
    ELSE
        v_reu_trend := 0;
    END IF;

    -- Tasa de éxito (% de reencuentros sobre reportes)
    IF v_rep_30d > 0 THEN
        v_tasa_exito := ROUND((v_reu_30d::numeric / v_rep_30d) * 100.0, 1);
    ELSIF v_total_reportes > 0 THEN
        v_tasa_exito := ROUND((v_mascotas_reunidas::numeric / v_total_reportes) * 100.0, 1);
    ELSE
        v_tasa_exito := 0;
    END IF;

    IF v_rep_prev30d > 0 THEN
        v_tasa_exito_prev := ROUND((v_reu_prev30d::numeric / v_rep_prev30d) * 100.0, 1);
        v_tasa_trend := ROUND(v_tasa_exito - v_tasa_exito_prev, 1);
    END IF;

    -- MTTR: Tiempo de reencuentro en días (Mediana P50, Promedio y P90)
    SELECT 
        COALESCE(ROUND(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY GREATEST((EXTRACT(EPOCH FROM (actualizado_en - creado_en)) / 86400.0), 0.1))::numeric, 1), 0),
        COALESCE(ROUND(AVG(GREATEST((EXTRACT(EPOCH FROM (actualizado_en - creado_en)) / 86400.0), 0.1))::numeric, 1), 0),
        COALESCE(ROUND(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY GREATEST((EXTRACT(EPOCH FROM (actualizado_en - creado_en)) / 86400.0), 0.1))::numeric, 1), 0)
    INTO v_mttr_mediana, v_mttr_promedio, v_mttr_p90
    FROM reporte_mascotas
    WHERE estado = 4 AND eliminado = 0;

    -- Tendencia de MTTR (Mediana últimos 30d vs 30d previos)
    SELECT 
        COALESCE(ROUND(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY GREATEST((EXTRACT(EPOCH FROM (actualizado_en - creado_en)) / 86400.0), 0.1))::numeric, 1), v_mttr_mediana)
    INTO v_mttr_mediana_prev
    FROM reporte_mascotas
    WHERE estado = 4 AND eliminado = 0 AND actualizado_en >= (NOW() - INTERVAL '60 days') AND actualizado_en < (NOW() - INTERVAL '30 days');

    IF v_mttr_mediana_prev > 0 THEN
        v_mttr_trend := ROUND(v_mttr_mediana - v_mttr_mediana_prev, 1);
    END IF;

    v_impacto_rescate := jsonb_build_object(
        'ReportadasPeriodo', v_rep_30d,
        'ReportadasTendencia', v_rep_trend,
        'ReunidasPeriodo', v_reu_30d,
        'ReunidasTendencia', v_reu_trend,
        'TasaExito', v_tasa_exito,
        'TasaExitoTendencia', v_tasa_trend,
        'MttrMedianaDias', v_mttr_mediana,
        'MttrPromedioDias', v_mttr_promedio,
        'MttrP90Dias', v_mttr_p90,
        'MttrTendenciaDias', v_mttr_trend
    );

    -- Consolidación del JSON
    v_resultado := jsonb_build_object(
        'TotalUsuarios', v_total_usuarios,
        'UsuariosActivos24h', v_usuarios_activos_24h,
        'TotalReportes', v_total_reportes,
        'ReportesHoy', v_reportes_hoy,
        'MascotasReunidas', v_mascotas_reunidas,
        'EspeciesPopulares', COALESCE(v_especies_populares, '{}'::jsonb),
        'ReportesPorEstado', v_reportes_por_estado,
        'ImpactoRescate', v_impacto_rescate
    );

    RETURN v_resultado;
END;
$$ LANGUAGE plpgsql;

-- STATS DE USUARIO: Consolida los 3 conteos de perfil/admin en 1 solo viaje (antes eran 3 goroutines por cada GetByID)
DROP FUNCTION IF EXISTS fn_obtener_stats_usuario(uuid);
CREATE OR REPLACE FUNCTION fn_obtener_stats_usuario(p_id_usuario UUID)
RETURNS TABLE (
    reportes_creados BIGINT,
    denuncias_hechas BIGINT,
    denuncias_recibidas BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        (SELECT COUNT(*) FROM reporte_mascotas WHERE id_usuario = p_id_usuario) AS reportes_creados,
        (SELECT COUNT(*) FROM denuncia WHERE id_denunciante = p_id_usuario) AS denuncias_hechas,
        (
            SELECT COUNT(*) FROM denuncia d
            WHERE (d.tipo_objetivo = 'perfil' AND d.id_objetivo = p_id_usuario)
               OR (d.tipo_objetivo = 'reporte' AND EXISTS (
                    SELECT 1 FROM reporte_mascotas rm
                    WHERE rm.id_reporte_mascota = d.id_objetivo AND rm.id_usuario = p_id_usuario
               ))
               OR (d.tipo_objetivo = 'comentario' AND EXISTS (
                    SELECT 1 FROM comentario_reportes cr
                    WHERE cr.id_comentario = d.id_objetivo AND cr.id_usuario = p_id_usuario
               ))
        ) AS denuncias_recibidas;
END;
$$ LANGUAGE plpgsql;

