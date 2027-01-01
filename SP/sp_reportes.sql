-- ==========================================
-- MÓDULO DE REPORTES Y FEED
-- ==========================================

-- FEED DE MASCOTAS: Con filtrado geoespacial, búsqueda, fechas, ubicación y metadatos de interacción
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN
        SELECT oid::regprocedure AS sig
        FROM pg_proc
        WHERE proname = 'fn_obtener_feed_mascotas'
          AND pronamespace = 'public'::regnamespace
    LOOP
        EXECUTE 'DROP FUNCTION IF EXISTS ' || r.sig;
    END LOOP;
    DROP FUNCTION IF EXISTS fn_obtener_feed_mascotas_v2(uuid, double precision, double precision, double precision, text, int, uuid, uuid, uuid, date, date, int, int, text, text, text, text, text);
END $$;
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
    p_start_date DATE DEFAULT NULL,
    p_end_date DATE DEFAULT NULL,
    p_limit INT DEFAULT 12,
    p_offset INT DEFAULT 0,
    p_order_by TEXT DEFAULT 'desc',  -- 'asc' = más antiguos, 'desc' = más recientes
    p_ubicacion TEXT DEFAULT NULL,
    p_departamento TEXT DEFAULT NULL,
    p_provincia TEXT DEFAULT NULL,
    p_distrito TEXT DEFAULT NULL
)
RETURNS TABLE (
    id_reporte_mascota UUID,
    distancia_metros FLOAT,
    calc_likes INT,
    calc_comentarios INT,
    liked_por_usuario BOOLEAN,
    compartido_por_id UUID,
    compartido_por_nombre TEXT,
    creado_en_feed TIMESTAMP WITH TIME ZONE,
    total_count BIGINT
) AS $$
DECLARE
    v_ubicacion TEXT := NULLIF(translate(lower(trim(COALESCE(p_ubicacion, ''))), 'áéíóúüñ', 'aeiouun'), '');
    v_depto     TEXT := NULLIF(translate(lower(trim(COALESCE(p_departamento, ''))), 'áéíóúüñ', 'aeiouun'), '');
    v_prov      TEXT := NULLIF(translate(lower(trim(COALESCE(p_provincia, ''))), 'áéíóúüñ', 'aeiouun'), '');
    v_dist      TEXT := NULLIF(translate(lower(trim(COALESCE(p_distrito, ''))), 'áéíóúüñ', 'aeiouun'), '');
BEGIN
    RETURN QUERY
    WITH items_feed AS (
        -- 1. Reportes originales
        SELECT 
            rm.id_reporte_mascota,
            rm.creado_en as creado_en_feed,
            NULL::UUID as compartido_por_id,
            NULL::TEXT as compartido_por_nombre,
            rm.id_usuario as id_autor_original,
            rm.esta_archivado,
            rm.nombre,
            rm.descripcion,
            rm.estado,
            rm.reunido_en,
            rm.id_especie,
            rm.id_raza,
            rm.ubicacion,
            rm.departamento,
            rm.provincia,
            rm.distrito,
            rm.direccion,
            COALESCE(rm.total_likes, 0)::INT as total_likes,
            COALESCE(rm.total_comentarios, 0)::INT as total_comentarios
        FROM reporte_mascotas rm
        WHERE rm.eliminado = 0
        
        UNION ALL
        
        -- 2. Reportes compartidos (reposts)
        SELECT 
            rm.id_reporte_mascota,
            c.creado_en as creado_en_feed,
            c.id_usuario as compartido_por_id,
            u.nombre as compartido_por_nombre,
            rm.id_usuario as id_autor_original,
            rm.esta_archivado,
            rm.nombre,
            rm.descripcion,
            rm.estado,
            rm.reunido_en,
            rm.id_especie,
            rm.id_raza,
            rm.ubicacion,
            rm.departamento,
            rm.provincia,
            rm.distrito,
            rm.direccion,
            COALESCE(rm.total_likes, 0)::INT as total_likes,
            COALESCE(rm.total_comentarios, 0)::INT as total_comentarios
        FROM compartido_reportes c
        JOIN reporte_mascotas rm ON rm.id_reporte_mascota = c.id_reporte_mascota
        JOIN usuarios u ON u.id_usuario = c.id_usuario
        WHERE rm.eliminado = 0
    ),
    -- Paginamos ANTES de evaluar EXISTS(like_reportes) para no correr subqueries sobre miles de filas descartadas
    pagina AS (
        SELECT
            f.id_reporte_mascota,
            CASE 
                WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL THEN 
                    ST_Distance(f.ubicacion, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography)
                ELSE 0.0
            END as distancia_metros,
            f.total_likes as calc_likes,
            f.total_comentarios as calc_comentarios,
            f.compartido_por_id,
            f.compartido_por_nombre,
            f.creado_en_feed,
            COUNT(*) OVER() as total_count
        FROM items_feed f
        WHERE f.esta_archivado = false
        -- Si es perfil de usuario (p_id_autor), se muestran sus posts creados y los que compartió
        AND (p_id_autor IS NULL OR f.id_autor_original = p_id_autor OR f.compartido_por_id = p_id_autor)
        -- Excluir compartidos del usuario actual si estamos viendo el feed general (p_id_autor IS NULL)
        AND (
            p_id_autor IS NOT NULL
            OR p_id_usuario_actual IS NULL
            OR f.compartido_por_id IS NULL
            OR (
                f.compartido_por_id <> p_id_usuario_actual
                AND f.id_autor_original <> p_id_usuario_actual
            )
        )
        AND (p_search IS NULL OR f.nombre ILIKE '%' || p_search || '%' OR f.descripcion ILIKE '%' || p_search || '%')
        AND (
            p_estado IS NULL 
            OR p_estado = 0 
            OR f.estado = p_estado 
            OR (p_estado = 4 AND f.reunido_en IS NOT NULL)
            OR (p_estado = 2 AND f.estado = 3) 
            OR (p_estado = 3 AND f.estado = 2)
        )
        AND (p_id_especie IS NULL OR f.id_especie = p_id_especie)
        AND (p_id_raza IS NULL OR f.id_raza = p_id_raza)
        AND (p_start_date IS NULL OR f.creado_en_feed::DATE >= p_start_date)
        AND (p_end_date IS NULL OR f.creado_en_feed::DATE <= p_end_date)
        AND (v_depto IS NULL OR translate(lower(COALESCE(f.departamento, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_depto || '%')
        AND (v_prov IS NULL OR translate(lower(COALESCE(f.provincia, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_prov || '%')
        AND (v_dist IS NULL OR translate(lower(COALESCE(f.distrito, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_dist || '%')
        AND (
            v_ubicacion IS NULL
            OR translate(lower(COALESCE(f.departamento, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_ubicacion || '%'
            OR translate(lower(COALESCE(f.provincia, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_ubicacion || '%'
            OR translate(lower(COALESCE(f.distrito, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_ubicacion || '%'
            OR translate(lower(COALESCE(f.direccion, '')), 'áéíóúüñ', 'aeiouun') LIKE '%' || v_ubicacion || '%'
        )
        AND (
            (p_lat IS NULL OR p_lng IS NULL OR p_radio_metros IS NULL) 
            OR 
            ST_DWithin(f.ubicacion, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography, p_radio_metros)
        )
        ORDER BY 
            -- Prioridad 1: si hay geo-filtro activo, ordenar por distancia primero
            CASE WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL AND p_radio_metros IS NOT NULL THEN distancia_metros ELSE NULL END ASC NULLS LAST,
            -- Prioridad 2: orden por fecha según el parámetro del usuario
            CASE WHEN p_order_by = 'asc'  THEN f.creado_en_feed END ASC,
            CASE WHEN p_order_by = 'desc' THEN f.creado_en_feed END DESC
        LIMIT p_limit OFFSET p_offset
    )
    SELECT 
        p.id_reporte_mascota,
        p.distancia_metros,
        p.calc_likes,
        p.calc_comentarios,
        CASE 
            WHEN p_id_usuario_actual IS NOT NULL THEN 
                EXISTS(SELECT 1 FROM like_reportes lr WHERE lr.id_reporte_mascota = p.id_reporte_mascota AND lr.id_usuario = p_id_usuario_actual AND lr.id_organizacion IS NULL)
            ELSE false
        END as liked_por_usuario,
        p.compartido_por_id,
        p.compartido_por_nombre,
        p.creado_en_feed,
        p.total_count
    FROM pagina p;
END;
$$ LANGUAGE plpgsql;


-- CREAR REPORTE: Atómico con PostGIS e imágenes
DROP FUNCTION IF EXISTS fn_crear_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[]);
DROP FUNCTION IF EXISTS fn_crear_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean, text);
DROP FUNCTION IF EXISTS fn_crear_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean, text, boolean, numeric);
DROP FUNCTION IF EXISTS fn_crear_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean, text, boolean, numeric, uuid);
CREATE OR REPLACE FUNCTION fn_crear_reporte(
    p_id_usuario UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT,
    p_estado BIGINT, p_lat NUMERIC, p_lng NUMERIC, p_ubicacion TEXT, p_radio NUMERIC,
    p_fecha TEXT, p_hora TEXT, p_depto TEXT, p_prov TEXT, p_dist TEXT,
    p_caracteristicas JSONB, p_imagenes TEXT[], p_collar BOOLEAN, p_collar_color TEXT,
    p_recompensa BOOLEAN, p_monto_recompensa NUMERIC,
    p_id_reporte UUID DEFAULT NULL
)
RETURNS UUID AS $$
DECLARE
    v_id_reporte UUID := COALESCE(p_id_reporte, gen_random_uuid());
    v_img TEXT;
BEGIN
    IF p_id_raza IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.razas WHERE id_raza = p_id_raza) THEN
        p_id_raza := NULL;
    END IF;

    IF p_id_especie IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.especies WHERE id_especie = p_id_especie) THEN
        p_id_especie := NULL;
    END IF;

    INSERT INTO reporte_mascotas (
        id_reporte_mascota, id_usuario, id_especie, id_raza, nombre, descripcion, estado,
        latitud, longitud, ubicacion, direccion, radio, fecha_avistamiento, hora_avistamiento,
        departamento, provincia, distrito, caracteristicas, esta_archivado, creado_en,
        collar, collar_color, recompensa, monto_recompensa
    ) VALUES (
        v_id_reporte, p_id_usuario, p_id_especie, p_id_raza, p_nombre, p_descripcion, p_estado,
        p_lat, p_lng, ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography, p_ubicacion, p_radio, p_fecha, p_hora,
        p_depto, p_prov, p_dist, p_caracteristicas, false, NOW(),
        p_collar, p_collar_color, p_recompensa, p_monto_recompensa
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
DROP FUNCTION IF EXISTS fn_actualizar_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean, boolean, text);
DROP FUNCTION IF EXISTS fn_actualizar_reporte(uuid, uuid, uuid, text, text, bigint, numeric, numeric, text, numeric, text, text, text, text, text, jsonb, text[], boolean, boolean, text, boolean, numeric);
CREATE OR REPLACE FUNCTION fn_actualizar_reporte(
    p_id_reporte UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT,
    p_estado BIGINT, p_lat NUMERIC, p_lng NUMERIC, p_ubicacion_txt TEXT, p_radio NUMERIC,
    p_fecha TEXT, p_hora TEXT, p_depto TEXT, p_prov TEXT, p_dist TEXT,
    p_caracteristicas JSONB, p_imagenes TEXT[], p_archivado BOOLEAN, p_collar BOOLEAN, p_collar_color TEXT,
    p_recompensa BOOLEAN, p_monto_recompensa NUMERIC
)
RETURNS VOID AS $$
BEGIN
    IF p_id_raza IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.razas WHERE id_raza = p_id_raza) THEN
        p_id_raza := NULL;
    END IF;

    IF p_id_especie IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.especies WHERE id_especie = p_id_especie) THEN
        p_id_especie := NULL;
    END IF;

    UPDATE reporte_mascotas SET
        id_especie = p_id_especie, id_raza = p_id_raza, nombre = p_nombre, descripcion = p_descripcion,
        estado = p_estado, latitud = p_lat, longitud = p_lng, 
        ubicacion = ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography,
        direccion = p_ubicacion_txt,
        radio = p_radio, fecha_avistamiento = p_fecha, hora_avistamiento = p_hora,
        departamento = p_depto, provincia = p_prov, distrito = p_dist,
        caracteristicas = p_caracteristicas, esta_archivado = p_archivado, actualizado_en = NOW(),
        collar = p_collar, collar_color = p_collar_color,
        recompensa = p_recompensa, monto_recompensa = p_monto_recompensa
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
DROP FUNCTION IF EXISTS fn_obtener_puntos_mapa(float, float, float, float, int, uuid, date, date);
DROP FUNCTION IF EXISTS fn_obtener_puntos_mapa;
CREATE OR REPLACE FUNCTION fn_obtener_puntos_mapa(
    p_min_lat FLOAT, p_max_lat FLOAT, p_min_lng FLOAT, p_max_lng FLOAT,
    p_estado INT DEFAULT NULL, p_id_especie UUID DEFAULT NULL,
    p_start_date DATE DEFAULT NULL, p_end_date DATE DEFAULT NULL
)
RETURNS TABLE (
    id_reporte_mascota UUID, nombre TEXT, estado INT, latitud FLOAT, longitud FLOAT, id_especie UUID, foto_principal TEXT
) AS $$
DECLARE
    v_centro GEOGRAPHY := ST_SetSRID(ST_Point((p_min_lng + p_max_lng) / 2.0, (p_min_lat + p_max_lat) / 2.0), 4326)::geography;
    v_radio_m FLOAT := GREATEST(((p_max_lat - p_min_lat) / 2.0) * 111000.0, 100.0);
BEGIN
    RETURN QUERY
    SELECT 
        rm.id_reporte_mascota,
        rm.nombre,
        rm.estado::INT,
        ST_Y(rm.ubicacion::geometry),
        ST_X(rm.ubicacion::geometry),
        rm.id_especie,
        COALESCE(img.url, '')::TEXT
    FROM reporte_mascotas rm
    LEFT JOIN LATERAL (
        SELECT im.url
        FROM imagen_mascota im
        WHERE im.id_reporte_mascota = rm.id_reporte_mascota
          AND im.url <> ''
        ORDER BY im.es_principal DESC, im.creado_en ASC
        LIMIT 1
    ) img ON true
    WHERE rm.esta_archivado = false
      AND rm.eliminado = 0
      AND rm.reunido_en IS NULL
      AND rm.estado <> 4
      AND rm.ubicacion IS NOT NULL
      -- Usa índice GIST directamente con filtrado radial exacto
      AND ST_DWithin(rm.ubicacion, v_centro, v_radio_m)
      AND (
          p_estado IS NULL 
          OR p_estado = 0 
          OR rm.estado = p_estado 
          OR (p_estado = 2 AND rm.estado = 3) 
          OR (p_estado = 3 AND rm.estado = 2)
      )
      AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie)
      AND (p_start_date IS NULL OR rm.creado_en::DATE >= p_start_date)
      AND (p_end_date IS NULL OR rm.creado_en::DATE <= p_end_date);
END;
$$ LANGUAGE plpgsql;

-- OBTENER REPORTES GUSTADOS: Filtrado por los likes dados por un usuario específico (paginado antes de evaluar EXISTS)
DROP FUNCTION IF EXISTS fn_obtener_reportes_gustados(uuid, uuid, int, int);
DROP FUNCTION IF EXISTS fn_obtener_reportes_gustados(uuid, uuid, date, date, int, int);
DROP FUNCTION IF EXISTS fn_obtener_reportes_gustados;
CREATE OR REPLACE FUNCTION fn_obtener_reportes_gustados(
    p_id_usuario_like UUID,
    p_id_usuario_actual UUID,
    p_start_date DATE DEFAULT NULL,
    p_end_date DATE DEFAULT NULL,
    p_limit INT DEFAULT 12,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    id_reporte_mascota UUID,
    distancia_metros FLOAT,
    calc_likes INT,
    calc_comentarios INT,
    liked_por_usuario BOOLEAN,
    compartido_por_id UUID,
    compartido_por_nombre TEXT,
    creado_en_feed TIMESTAMP WITH TIME ZONE,
    total_count BIGINT
) AS $$
BEGIN
    RETURN QUERY
    WITH pagina AS (
        SELECT
            rm.id_reporte_mascota,
            COALESCE(rm.total_likes, 0)::INT AS calc_likes,
            COALESCE(rm.total_comentarios, 0)::INT AS calc_comentarios,
            lr.creado_en AS creado_en_feed,
            COUNT(*) OVER() AS total_count
        FROM like_reportes lr
        JOIN reporte_mascotas rm ON rm.id_reporte_mascota = lr.id_reporte_mascota
        WHERE lr.id_usuario = p_id_usuario_like
          AND lr.id_organizacion IS NULL
          AND rm.esta_archivado = false
          AND rm.eliminado = 0
          AND (p_start_date IS NULL OR lr.creado_en::DATE >= p_start_date)
          AND (p_end_date IS NULL OR lr.creado_en::DATE <= p_end_date)
        ORDER BY lr.creado_en DESC
        LIMIT p_limit OFFSET p_offset
    )
    SELECT 
        p.id_reporte_mascota,
        0.0::FLOAT AS distancia_metros,
        p.calc_likes,
        p.calc_comentarios,
        CASE 
            WHEN p_id_usuario_actual IS NULL OR p_id_usuario_actual = p_id_usuario_like THEN true
            ELSE EXISTS(
                SELECT 1
                FROM like_reportes lr2
                WHERE lr2.id_reporte_mascota = p.id_reporte_mascota
                  AND lr2.id_usuario = p_id_usuario_actual
                  AND lr2.id_organizacion IS NULL
            )
        END AS liked_por_usuario,
        NULL::UUID AS compartido_por_id,
        NULL::TEXT AS compartido_por_nombre,
        p.creado_en_feed,
        p.total_count
    FROM pagina p;
END;
$$ LANGUAGE plpgsql;

-- BUSCAR REPORTES CERCANOS: Búsqueda geográfica radial ordenada por distancia usando PostGIS
DROP FUNCTION IF EXISTS fn_buscar_reportes_cercanos(numeric, numeric, numeric, integer, uuid, text, integer, integer);
CREATE OR REPLACE FUNCTION fn_buscar_reportes_cercanos(
    p_lat numeric,
    p_lng numeric,
    p_radio_km numeric,
    p_estado integer DEFAULT NULL,
    p_id_especie uuid DEFAULT NULL,
    p_search text DEFAULT NULL,
    p_limit integer DEFAULT 10,
    p_offset integer DEFAULT 0
)
RETURNS TABLE(
    id_reporte_mascota uuid,
    nombre text,
    estado bigint,
    latitud numeric,
    longitud numeric,
    distancia_metros double precision,
    creado_en timestamp without time zone,
    foto_principal text
) SECURITY DEFINER AS $$
DECLARE
    v_punto geography;
BEGIN
    -- Crear punto de referencia
    v_punto := ST_SetSRID(ST_MakePoint(p_lng, p_lat), 4326)::geography;

    RETURN QUERY
    SELECT 
        r.id_reporte_mascota,
        r.nombre,
        r.estado,
        r.latitud,
        r.longitud,
        ST_Distance(r.ubicacion, v_punto) AS distancia_metros,
        r.creado_en,
        (SELECT im.url FROM imagen_mascota im WHERE im.id_reporte_mascota = r.id_reporte_mascota AND im.es_principal = true LIMIT 1) AS foto_principal
    FROM reporte_mascotas r
    WHERE r.eliminado = 0
      AND r.esta_archivado = false
      -- Filtro geográfico por radio (conversión km a metros)
      AND ST_DWithin(r.ubicacion, v_punto, p_radio_km * 1000)
      -- Filtros opcionales
      AND (p_estado IS NULL OR r.estado = p_estado)
      AND (p_id_especie IS NULL OR r.id_especie = p_id_especie)
      AND (p_search IS NULL OR p_search = '' OR r.nombre ILIKE '%' || p_search || '%' OR r.descripcion ILIKE '%' || p_search || '%')
    ORDER BY distancia_metros ASC, r.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- ========================================================
-- REGISTRAR VISTA DE REPORTE (Agregación diaria ultra-eficiente)
-- ========================================================
DROP FUNCTION IF EXISTS fn_registrar_vista_reporte(uuid);
CREATE OR REPLACE FUNCTION fn_registrar_vista_reporte(p_id_reporte UUID)
RETURNS BIGINT AS $$
DECLARE
    v_total BIGINT;
BEGIN
    INSERT INTO reporte_vistas_diarias (id_reporte_mascota, fecha, total_vistas)
    VALUES (p_id_reporte, CURRENT_DATE, 1)
    ON CONFLICT (id_reporte_mascota, fecha)
    DO UPDATE SET total_vistas = reporte_vistas_diarias.total_vistas + 1;

    UPDATE reporte_mascotas
    SET total_vistas = COALESCE(total_vistas, 0) + 1
    WHERE id_reporte_mascota = p_id_reporte
    RETURNING total_vistas INTO v_total;

    RETURN COALESCE(v_total, 1);
END;
$$ LANGUAGE plpgsql;

-- ========================================================
-- RANKING DE REPORTES (Vistas, Comentarios, Compartidos, Likes por Período)
-- ========================================================
DROP FUNCTION IF EXISTS fn_obtener_ranking_reportes(text, text, integer);
CREATE OR REPLACE FUNCTION fn_obtener_ranking_reportes(
    p_metrica TEXT DEFAULT 'vistas',
    p_periodo TEXT DEFAULT '7d',
    p_limit INTEGER DEFAULT 10
)
RETURNS TABLE(
    id_reporte_mascota UUID,
    nombre TEXT,
    estado INT,
    tipo TEXT,
    raza TEXT,
    direccion TEXT,
    distrito TEXT,
    departamento TEXT,
    imagen_url TEXT,
    creado_en TIMESTAMP WITHOUT TIME ZONE,
    valor_periodo BIGINT,
    total_vistas BIGINT,
    total_comentarios BIGINT,
    total_likes BIGINT,
    total_compartidos BIGINT
) AS $$
DECLARE
    v_fecha_inicio TIMESTAMPTZ;
    v_fecha_fin TIMESTAMPTZ := NOW();
    v_date_inicio DATE;
    v_date_fin DATE := CURRENT_DATE;
BEGIN
    IF p_periodo = 'hoy' THEN
        v_date_inicio := CURRENT_DATE;
        v_fecha_inicio := CURRENT_DATE::TIMESTAMPTZ;
    ELSIF p_periodo = 'ayer' THEN
        v_date_inicio := CURRENT_DATE - 1;
        v_date_fin := CURRENT_DATE - 1;
        v_fecha_inicio := (CURRENT_DATE - 1)::TIMESTAMPTZ;
        v_fecha_fin := CURRENT_DATE::TIMESTAMPTZ;
    ELSIF p_periodo = '7d' THEN
        v_date_inicio := CURRENT_DATE - 7;
        v_fecha_inicio := NOW() - INTERVAL '7 days';
    ELSIF p_periodo = '30d' THEN
        v_date_inicio := CURRENT_DATE - 30;
        v_fecha_inicio := NOW() - INTERVAL '30 days';
    ELSIF p_periodo = '60d' THEN
        v_date_inicio := CURRENT_DATE - 60;
        v_fecha_inicio := NOW() - INTERVAL '60 days';
    ELSE -- 'all'
        v_date_inicio := '2000-01-01'::DATE;
        v_fecha_inicio := '2000-01-01'::TIMESTAMPTZ;
    END IF;

    RETURN QUERY
    -- Primero calcula solo el score y recorta al Top N (p_limit) ANTES de hacer JOINs de especie, raza, foto y compartidos
    WITH top_reportes AS (
        SELECT
            r.id_reporte_mascota,
            COALESCE(r.total_vistas, 0)::BIGINT AS g_total_vistas,
            r.creado_en,
            (
                CASE 
                    WHEN p_metrica = 'vistas' THEN
                        CASE 
                            WHEN p_periodo = 'all' THEN COALESCE(r.total_vistas, 0)
                            ELSE COALESCE((
                                SELECT SUM(rvd.total_vistas) 
                                FROM reporte_vistas_diarias rvd 
                                WHERE rvd.id_reporte_mascota = r.id_reporte_mascota 
                                  AND rvd.fecha >= v_date_inicio AND rvd.fecha <= v_date_fin
                            ), 0)
                        END
                    WHEN p_metrica = 'comentarios' THEN
                        CASE 
                            WHEN p_periodo = 'all' THEN COALESCE(r.total_comentarios, 0)
                            ELSE COALESCE((
                                SELECT COUNT(*) 
                                FROM comentario_reportes c 
                                WHERE c.id_reporte_mascota = r.id_reporte_mascota 
                                  AND c.esta_eliminado = false
                                  AND c.creado_en >= v_fecha_inicio AND c.creado_en <= v_fecha_fin
                            ), 0)
                        END
                    WHEN p_metrica = 'compartidos' THEN
                        CASE 
                            WHEN p_periodo = 'all' THEN COALESCE((SELECT COUNT(*) FROM compartido_reportes cr WHERE cr.id_reporte_mascota = r.id_reporte_mascota), 0)
                            ELSE COALESCE((
                                SELECT COUNT(*) 
                                FROM compartido_reportes cr 
                                WHERE cr.id_reporte_mascota = r.id_reporte_mascota 
                                  AND cr.creado_en >= v_fecha_inicio AND cr.creado_en <= v_fecha_fin
                            ), 0)
                        END
                    WHEN p_metrica = 'likes' THEN
                        CASE 
                            WHEN p_periodo = 'all' THEN COALESCE(r.total_likes, 0)
                            ELSE COALESCE((
                                SELECT COUNT(*) 
                                FROM like_reportes lr 
                                WHERE lr.id_reporte_mascota = r.id_reporte_mascota 
                                  AND lr.creado_en >= v_fecha_inicio AND lr.creado_en <= v_fecha_fin
                            ), 0)
                        END
                    ELSE
                        COALESCE(r.total_vistas, 0)
                END
            )::BIGINT AS calc_valor_periodo
        FROM reporte_mascotas r
        WHERE r.eliminado = 0
        ORDER BY calc_valor_periodo DESC, g_total_vistas DESC, r.creado_en DESC
        LIMIT p_limit
    )
    SELECT 
        r.id_reporte_mascota,
        COALESCE(r.nombre, 'Sin nombre')::TEXT AS nombre,
        r.estado::INT AS estado,
        COALESCE(e.nombre, 'Mascota')::TEXT AS tipo,
        COALESCE(rz.nombre, 'Mestizo')::TEXT AS raza,
        COALESCE(r.direccion, '')::TEXT AS direccion,
        COALESCE(r.distrito, '')::TEXT AS distrito,
        COALESCE(r.departamento, '')::TEXT AS departamento,
        COALESCE(img.url, '')::TEXT AS imagen_url,
        r.creado_en::TIMESTAMP WITHOUT TIME ZONE AS creado_en,
        t.calc_valor_periodo,
        t.g_total_vistas,
        COALESCE(r.total_comentarios, 0)::BIGINT,
        COALESCE(r.total_likes, 0)::BIGINT,
        COALESCE((SELECT COUNT(*) FROM compartido_reportes cr WHERE cr.id_reporte_mascota = r.id_reporte_mascota), 0)::BIGINT
    FROM top_reportes t
    JOIN reporte_mascotas r ON r.id_reporte_mascota = t.id_reporte_mascota
    LEFT JOIN especies e ON e.id_especie = r.id_especie
    LEFT JOIN razas rz ON rz.id_raza = r.id_raza
    LEFT JOIN LATERAL (
        SELECT im.url
        FROM imagen_mascota im
        WHERE im.id_reporte_mascota = r.id_reporte_mascota
          AND im.url <> ''
        ORDER BY im.es_principal DESC, im.creado_en ASC
        LIMIT 1
    ) img ON true
    ORDER BY t.calc_valor_periodo DESC, t.g_total_vistas DESC, r.creado_en DESC;
END;
$$ LANGUAGE plpgsql;

