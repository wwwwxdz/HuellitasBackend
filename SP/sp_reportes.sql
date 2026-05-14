-- ==========================================
-- MÓDULO DE REPORTES Y FEED
-- ==========================================

-- FEED DE MASCOTAS: Con filtrado geoespacial, búsqueda y metadatos de interacción
DROP FUNCTION IF EXISTS fn_obtener_feed_mascotas(uuid, float, float, float, text, int, uuid, uuid, uuid, int, int);
CREATE OR REPLACE FUNCTION fn_obtener_feed_mascotas(
    p_id_usuario_actual UUID,
    p_lat FLOAT DEFAULT NULL,
    p_lng FLOAT DEFAULT NULL,
    p_radio_metros FLOAT DEFAULT NULL,
    p_search TEXT DEFAULT NULL,
    p_estado INT DEFAULT NULL,
    p_id_especie UUID DEFAULT NULL,
    p_id_raza UUID DEFAULT NULL,
    p_id_autor UUID DEFAULT NULL,
    p_limit INT DEFAULT 12,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    id_reporte_mascota UUID,
    distancia_metros FLOAT,
    calc_likes INT,
    calc_comentarios INT,
    liked_por_usuario BOOLEAN,
    total_count BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        rm.id_reporte_mascota,
        CASE 
            WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL THEN 
                ST_Distance(rm.ubicacion, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography)
            ELSE 0.0
        END as distancia_metros,
        (SELECT COUNT(*)::INT FROM like_reportes lr WHERE lr.id_reporte_mascota = rm.id_reporte_mascota) as calc_likes,
        (SELECT COUNT(*)::INT FROM comentario_reportes cr WHERE cr.id_reporte_mascota = rm.id_reporte_mascota AND cr.esta_eliminado = false) as calc_comentarios,
        CASE 
            WHEN p_id_usuario_actual IS NOT NULL THEN 
                EXISTS(SELECT 1 FROM like_reportes lr WHERE lr.id_reporte_mascota = rm.id_reporte_mascota AND lr.id_usuario = p_id_usuario_actual)
            ELSE false
        END as liked_por_usuario,
        COUNT(*) OVER() as total_count -- Conteo total respetando todos los filtros
    FROM reporte_mascotas rm
    WHERE rm.esta_archivado = false
    -- Filtro por búsqueda de texto
    AND (p_search IS NULL OR rm.nombre ILIKE '%' || p_search || '%' OR rm.descripcion ILIKE '%' || p_search || '%')
    -- Filtro por estado
    AND (p_estado IS NULL OR p_estado = 0 OR rm.estado = p_estado)
    -- Filtro por especie
    AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie)
    -- Filtro por raza
    AND (p_id_raza IS NULL OR rm.id_raza = p_id_raza)
    -- Filtro por autor
    AND (p_id_autor IS NULL OR rm.id_usuario = p_id_autor)
    -- FILTRO GEOGRÁFICO (PostGIS)
    AND (
        (p_lat IS NULL OR p_lng IS NULL OR p_radio_metros IS NULL) 
        OR 
        ST_DWithin(rm.ubicacion, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography, p_radio_metros)
    )
    ORDER BY 
        CASE WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_radio_metros IS NOT NULL THEN 2 ELSE 1 END,
        distancia_metros ASC,
        rm.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- PUNTOS DEL MAPA: Carga ligera para marcadores masivos
DROP FUNCTION IF EXISTS fn_obtener_puntos_mapa(float, float, float, float, int, uuid);
CREATE OR REPLACE FUNCTION fn_obtener_puntos_mapa(
    p_min_lat FLOAT, p_max_lat FLOAT, p_min_lng FLOAT, p_max_lng FLOAT,
    p_estado INT DEFAULT NULL, p_id_especie UUID DEFAULT NULL
)
RETURNS TABLE (
    id_reporte_mascota UUID, nombre TEXT, estado INT, latitud FLOAT, longitud FLOAT, id_especie UUID, foto_principal TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        rm.id_reporte_mascota, rm.nombre, rm.estado, ST_Y(rm.ubicacion::geometry), ST_X(rm.ubicacion::geometry), rm.id_especie,
        (SELECT im.url FROM imagen_mascota im WHERE im.id_reporte_mascota = rm.id_reporte_mascota LIMIT 1)
    FROM reporte_mascotas rm
    WHERE rm.esta_archivado = false
    AND ST_Y(rm.ubicacion::geometry) BETWEEN p_min_lat AND p_max_lat
    AND ST_X(rm.ubicacion::geometry) BETWEEN p_min_lng AND p_max_lng
    AND (p_estado IS NULL OR p_estado = 0 OR rm.estado = p_estado)
    AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie);
END;
$$ LANGUAGE plpgsql;
