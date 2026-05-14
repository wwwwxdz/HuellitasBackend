-- Function to get a user's chat list with the last message and participant info.
-- Optimized using DISTINCT ON for better performance.

CREATE OR REPLACE FUNCTION fn_obtener_mis_chats(p_id_usuario UUID)
RETURNS TABLE (
    id_chat UUID,
    id_usuario_uno TEXT,
    id_usuario_dos TEXT,
    oculto_por_uno BOOLEAN,
    oculto_por_dos BOOLEAN,
    creado_en TIMESTAMPTZ,
    -- Usuario Uno info
    u1_nombre TEXT,
    u1_foto_perfil TEXT,
    -- Usuario Dos info
    u2_nombre TEXT,
    u2_foto_perfil TEXT,
    -- Ultimo Mensaje info
    m_id_mensaje UUID,
    m_contenido TEXT,
    m_tipo TEXT,
    m_creado_en TIMESTAMPTZ,
    m_id_remitente TEXT,
    m_leido BOOLEAN
) AS $$
BEGIN
    RETURN QUERY
    WITH mis_chats AS (
        SELECT c.*
        FROM chats c
        WHERE (c.id_usuario_uno = p_id_usuario::text AND c.oculto_por_uno = false)
           OR (c.id_usuario_dos = p_id_usuario::text AND c.oculto_por_dos = false)
    ),
    ultimos_mensajes AS (
        SELECT DISTINCT ON (m.id_chat) m.*
        FROM mensajes m
        JOIN mis_chats mc ON m.id_chat = mc.id_chat
        ORDER BY m.id_chat, m.creado_en DESC
    )
    SELECT 
        c.id_chat::uuid,
        c.id_usuario_uno,
        c.id_usuario_dos,
        c.oculto_por_uno,
        c.oculto_por_dos,
        c.creado_en,
        u1.nombre,
        u1.foto_perfil,
        u2.nombre,
        u2.foto_perfil,
        um.id_mensaje,
        um.contenido,
        um.tipo,
        um.creado_en,
        um.id_remitente,
        um.leido
    FROM mis_chats c
    LEFT JOIN usuarios u1 ON c.id_usuario_uno = u1.id_usuario::text
    LEFT JOIN usuarios u2 ON c.id_usuario_dos = u2.id_usuario::text
    LEFT JOIN ultimos_mensajes um ON c.id_chat = um.id_chat
    ORDER BY COALESCE(um.creado_en, c.creado_en) DESC;
END;
$$ LANGUAGE plpgsql;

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


CREATE OR REPLACE FUNCTION fn_obtener_comentarios_reporte(
    p_id_reporte UUID,
    p_id_usuario_actual TEXT DEFAULT NULL
)
RETURNS TABLE (
    id_comentario UUID,
    id_reporte_mascota UUID,
    id_usuario TEXT,
    id_comentario_padre UUID,
    contenido TEXT,
    creado_en TIMESTAMPTZ,
    esta_eliminado BOOLEAN,
    -- Usuario info
    u_nombre TEXT,
    u_foto_perfil TEXT,
    -- Stats
    total_likes BIGINT,
    is_liked BOOLEAN,
    nivel INT
) AS $$
BEGIN
    RETURN QUERY
    WITH RECURSIVE comentarios_tree AS (
        -- Caso base: Comentarios principales (padres)
        SELECT 
            c.id_comentario, c.id_reporte_mascota, c.id_usuario, 
            c.id_comentario_padre, c.contenido, c.creado_en, 
            c.esta_eliminado, 0 as nivel
        FROM comentario_reportes c
        WHERE c.id_reporte_mascota = p_id_reporte 
          AND c.id_comentario_padre IS NULL
          AND c.esta_eliminado = false

        UNION ALL

        -- Paso recursivo: Respuestas
        SELECT 
            c.id_comentario, c.id_reporte_mascota, c.id_usuario, 
            c.id_comentario_padre, c.contenido, c.creado_en, 
            c.esta_eliminado, ct.nivel + 1
        FROM comentario_reportes c
        INNER JOIN comentarios_tree ct ON c.id_comentario_padre = ct.id_comentario
        WHERE c.esta_eliminado = false
    )
    SELECT 
        ct.id_comentario,
        ct.id_reporte_mascota,
        ct.id_usuario,
        ct.id_comentario_padre,
        ct.contenido,
        ct.creado_en,
        ct.esta_eliminado,
        u.nombre,
        u.foto_perfil,
        (SELECT COUNT(*) FROM like_comentarios lc WHERE lc.id_comentario = ct.id_comentario) as total_likes,
        EXISTS(SELECT 1 FROM like_comentarios lu WHERE lu.id_comentario = ct.id_comentario AND lu.id_usuario = p_id_usuario_actual) as is_liked,
        ct.nivel
    FROM comentarios_tree ct
    LEFT JOIN usuarios u ON ct.id_usuario = u.id_usuario::text
    ORDER BY ct.creado_en DESC, ct.nivel ASC;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_buscar_usuarios_admin(
    p_search TEXT DEFAULT NULL,
    p_rol_slug TEXT DEFAULT NULL,
    p_estado TEXT DEFAULT NULL, -- ONLINE, OFFLINE, BANEADO, LIMPIO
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




CREATE OR REPLACE FUNCTION fn_obtener_puntos_mapa(
    p_lat_min FLOAT,
    p_lat_max FLOAT,
    p_lng_min FLOAT,
    p_lng_max FLOAT,
    p_estado INT DEFAULT NULL,
    p_id_especie UUID DEFAULT NULL
)
RETURNS TABLE (
    id_reporte_mascota UUID,
    nombre TEXT,
    estado INT,
    latitud FLOAT,
    longitud FLOAT,
    id_especie UUID,
    foto_principal TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        rm.id_reporte_mascota,
        rm.nombre,
        rm.estado,
        ST_Y(rm.ubicacion::geometry) as latitud,
        ST_X(rm.ubicacion::geometry) as longitud,
        rm.id_especie,
        (SELECT im.url FROM imagen_mascotas im WHERE im.id_reporte_mascota = rm.id_reporte_mascota LIMIT 1) as foto
    FROM reporte_mascotas rm
    WHERE 
        rm.esta_archivado = false
        AND (p_estado IS NULL OR rm.estado = p_estado)
        AND (p_id_especie IS NULL OR rm.id_especie = p_id_especie)
        AND rm.ubicacion && ST_MakeEnvelope(p_lng_min, p_lat_min, p_lng_max, p_lat_max, 4326);
END;
$$ LANGUAGE plpgsql;
