CREATE OR REPLACE FUNCTION fn_obtener_usuarios_para_alerta_mascota(
    p_latitud NUMERIC,
    p_longitud NUMERIC,
    p_id_autor_reporte UUID -- Para no notificarse a sí mismo
)
RETURNS TABLE (
    id_usuario UUID,
    nombre TEXT,
    email TEXT,
    distancia_metros FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        u.id_usuario,
        u.nombre,
        u.email,
        ST_Distance(u.ubicacion, ST_SetSRID(ST_MakePoint(p_longitud, p_latitud), 4326)::geography) as distancia
    FROM usuarios u
    WHERE 
        u.id_usuario <> p_id_autor_reporte
        AND u.esta_baneado = false
        AND u.ubicacion IS NOT NULL
        AND u.radio IS NOT NULL
        -- Lógica de Geofencing: La mascota está dentro del radio del usuario
        AND ST_DWithin(
            u.ubicacion, 
            ST_SetSRID(ST_MakePoint(p_longitud, p_latitud), 4326)::geography, 
            u.radio
        )
    ORDER BY distancia ASC;
END;
$$ LANGUAGE plpgsql;



CREATE OR REPLACE FUNCTION fn_obtener_feed_mascotas(
    p_usuario_actual_id UUID,
    p_latitud NUMERIC DEFAULT NULL,
    p_longitud NUMERIC DEFAULT NULL,
    p_radio_metros NUMERIC DEFAULT NULL,
    p_search TEXT DEFAULT NULL,
    p_estado INT DEFAULT NULL,
    p_id_especie UUID DEFAULT NULL,
    p_id_raza UUID DEFAULT NULL,
    p_id_autor UUID DEFAULT NULL,
    p_limite INT DEFAULT 12,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    id_reporte_mascota UUID,
    distancia_metros FLOAT,
    calc_likes BIGINT,
    calc_comentarios BIGINT,
    liked_por_usuario BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        rm.id_reporte_mascota,
        -- Distancia (solo si se envían coordenadas)
        CASE 
            WHEN p_latitud IS NOT NULL AND p_longitud IS NOT NULL 
            THEN ST_Distance(rm.ubicacion, ST_SetSRID(ST_MakePoint(p_longitud, p_latitud), 4326)::geography)
            ELSE 0 
        END as distancia,
        -- Conteos
        (SELECT COUNT(*) FROM like_reportes lr WHERE lr.id_reporte_mascota = rm.id_reporte_mascota) as likes,
        (SELECT COUNT(*) FROM comentario_reportes cr WHERE cr.id_reporte_mascota = rm.id_reporte_mascota AND cr.esta_eliminado = false) as comentarios,
        -- Like del usuario
        EXISTS(SELECT 1 FROM like_reportes lu WHERE lu.id_usuario = p_usuario_actual_id AND lu.id_reporte_mascota = rm.id_reporte_mascota) as liked
    FROM reporte_mascotas rm
    WHERE 
        rm.esta_archivado = false
        -- Filtros Dinámicos
        AND (p_search IS NULL OR rm.nombre ILIKE '%' || p_search || '%')
        AND (p_estado IS NULL OR rm.estado = p_estado)
        AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie)
        AND (p_id_raza IS NULL OR rm.id_raza = p_id_raza)
        AND (p_id_autor IS NULL OR rm.id_usuario = p_id_autor)
        -- Filtro Espacial (solo si hay radio)
        AND (p_radio_metros IS NULL OR ST_DWithin(rm.ubicacion, ST_SetSRID(ST_MakePoint(p_longitud, p_latitud), 4326)::geography, p_radio_metros))
    ORDER BY rm.creado_en DESC
    LIMIT p_limite OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

