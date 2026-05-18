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
        COUNT(*) OVER() as total_count
    FROM reporte_mascotas rm
    WHERE rm.esta_archivado = false
    AND (p_search IS NULL OR rm.nombre ILIKE '%' || p_search || '%' OR rm.descripcion ILIKE '%' || p_search || '%')
    AND (p_estado IS NULL OR p_estado = 0 OR rm.estado = p_estado)
    AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie)
    AND (p_id_raza IS NULL OR rm.id_raza = p_id_raza)
    AND (p_id_autor IS NULL OR rm.id_usuario = p_id_autor)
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

-- CREAR REPORTE: Atómico con PostGIS e imágenes
DROP FUNCTION IF EXISTS fn_crear_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[]);
CREATE OR REPLACE FUNCTION fn_crear_reporte(
    p_id_usuario UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT,
    p_estado BIGINT, p_lat NUMERIC, p_lng NUMERIC, p_ubicacion TEXT, p_radio NUMERIC,
    p_fecha TEXT, p_hora TEXT, p_depto TEXT, p_prov TEXT, p_dist TEXT,
    p_caracteristicas JSONB, p_imagenes TEXT[]
)
RETURNS UUID AS $$
DECLARE
    v_id_reporte UUID := gen_random_uuid();
    v_img TEXT;
BEGIN
    INSERT INTO reporte_mascotas (
        id_reporte_mascota, id_usuario, id_especie, id_raza, nombre, descripcion, estado,
        latitud, longitud, ubicacion, direccion, radio, fecha_avistamiento, hora_avistamiento,
        departamento, provincia, distrito, caracteristicas, esta_archivado, creado_en
    ) VALUES (
        v_id_reporte, p_id_usuario, p_id_especie, p_id_raza, p_nombre, p_descripcion, p_estado,
        p_lat, p_lng, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography, p_ubicacion, p_radio, p_fecha, p_hora,
        p_depto, p_prov, p_dist, p_caracteristicas, false, NOW()
    );

    IF p_imagenes IS NOT NULL THEN
        FOREACH v_img IN ARRAY p_imagenes LOOP
            INSERT INTO imagen_mascota (id_imagen_mascota, id_reporte_mascota, url, creado_en)
            VALUES (gen_random_uuid(), v_id_reporte, v_img, NOW());
        END LOOP;
    END IF;

    RETURN v_id_reporte;
END;
$$ LANGUAGE plpgsql;

-- ACTUALIZAR REPORTE
DROP FUNCTION IF EXISTS fn_actualizar_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean);
CREATE OR REPLACE FUNCTION fn_actualizar_reporte(
    p_id_reporte UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT,
    p_estado BIGINT, p_lat NUMERIC, p_lng NUMERIC, p_ubicacion_txt TEXT, p_radio NUMERIC,
    p_fecha TEXT, p_hora TEXT, p_depto TEXT, p_prov TEXT, p_dist TEXT,
    p_caracteristicas JSONB, p_imagenes TEXT[], p_archivado BOOLEAN
)
RETURNS VOID AS $$
BEGIN
    UPDATE reporte_mascotas SET
        id_especie = p_id_especie, id_raza = p_id_raza, nombre = p_nombre, descripcion = p_descripcion,
        estado = p_estado, latitud = p_lat, longitud = p_lng, 
        ubicacion = ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography,
        direccion = p_ubicacion_txt,
        radio = p_radio, fecha_avistamiento = p_fecha, hora_avistamiento = p_hora,
        departamento = p_depto, provincia = p_prov, distrito = p_dist,
        caracteristicas = p_caracteristicas, esta_archivado = p_archivado, actualizado_en = NOW()
    WHERE id_reporte_mascota = p_id_reporte;

    -- Actualización simple de imágenes (borrar y re-insertar para simplicidad en este SP)
    DELETE FROM imagen_mascota WHERE id_reporte_mascota = p_id_reporte;
    IF p_imagenes IS NOT NULL THEN
        FOR i IN 1..array_length(p_imagenes, 1) LOOP
            INSERT INTO imagen_mascota (id_imagen_mascota, id_reporte_mascota, url, creado_en)
            VALUES (gen_random_uuid(), p_id_reporte, p_imagenes[i], NOW());
        END LOOP;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- ELIMINAR REPORTE (Soft Delete)
DROP FUNCTION IF EXISTS fn_eliminar_reporte(uuid);
CREATE OR REPLACE FUNCTION fn_eliminar_reporte(p_id UUID)
RETURNS VOID AS $$
BEGIN
    UPDATE reporte_mascotas SET esta_archivado = true WHERE id_reporte_mascota = p_id;
END;
$$ LANGUAGE plpgsql;

-- ELIMINAR EN MASA
DROP FUNCTION IF EXISTS fn_eliminar_reportes_bulk(uuid[]);
CREATE OR REPLACE FUNCTION fn_eliminar_reportes_bulk(p_ids UUID[])
RETURNS VOID AS $$
BEGIN
    UPDATE reporte_mascotas SET esta_archivado = true WHERE id_reporte_mascota = ANY(p_ids);
END;
$$ LANGUAGE plpgsql;

-- PUNTOS DEL MAPA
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
