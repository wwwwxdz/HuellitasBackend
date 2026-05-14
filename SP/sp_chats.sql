-- ==========================================
-- 1. MÓDULO DE CHATS Y MENSAJES
-- ==========================================

-- ENVIAR MENSAJE: Atómico, activa visibilidad y retorna destinatario para WS
DROP FUNCTION IF EXISTS fn_enviar_mensaje(uuid, uuid, text, text, uuid);
CREATE OR REPLACE FUNCTION fn_enviar_mensaje(
    p_id_chat UUID,
    p_id_remitente UUID,
    p_contenido TEXT,
    p_tipo TEXT DEFAULT 'texto',
    p_id_reporte UUID DEFAULT NULL
)
RETURNS TABLE (
    id_mensaje UUID,
    id_destinatario UUID,
    creado_en TIMESTAMPTZ
) AS $$
DECLARE
    v_id_mensaje UUID := gen_random_uuid();
    v_creado_en TIMESTAMPTZ := NOW();
    v_destinatario UUID;
BEGIN
    SELECT CASE WHEN id_usuario_uno::text = p_id_remitente::text THEN id_usuario_dos ELSE id_usuario_uno END INTO v_destinatario
    FROM chats WHERE id_chat::text = p_id_chat::text;

    INSERT INTO mensajes (id_mensaje, id_chat, id_remitente, contenido, tipo, id_reporte_mascota, leido, creado_en)
    VALUES (v_id_mensaje, p_id_chat, p_id_remitente, p_contenido, p_tipo, p_id_reporte, false, v_creado_en);

    UPDATE chats SET oculto_por_uno = false, oculto_por_dos = false WHERE id_chat::text = p_id_chat::text;
    RETURN QUERY SELECT v_id_mensaje, v_destinatario, v_creado_en;
END;
$$ LANGUAGE plpgsql;

-- OBTENER MENSAJES: Con preloads optimizados y marcado de lectura automático
DROP FUNCTION IF EXISTS fn_obtener_mensajes_chat(uuid, uuid, int, int);
CREATE OR REPLACE FUNCTION fn_obtener_mensajes_chat(
    p_id_chat UUID,
    p_id_usuario_leyendo UUID,
    p_limit INT DEFAULT 50,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    total_count BIGINT,
    id_mensaje UUID,
    id_remitente UUID,
    remitente_nombre TEXT,
    remitente_foto TEXT,
    contenido TEXT,
    tipo TEXT,
    id_reporte UUID,
    reporte_nombre TEXT,
    reporte_foto TEXT,
    leido BOOLEAN,
    creado_en TIMESTAMPTZ,
    remitente_ultimo_ping TIMESTAMPTZ
) AS $$
DECLARE v_total BIGINT;
BEGIN
    UPDATE mensajes SET leido = true 
    WHERE mensajes.id_chat::text = p_id_chat::text AND mensajes.id_remitente::text <> p_id_usuario_leyendo::text AND mensajes.leido = false;

    SELECT COUNT(*) INTO v_total FROM mensajes WHERE mensajes.id_chat::text = p_id_chat::text;

    RETURN QUERY
    SELECT 
        v_total, m.id_mensaje, m.id_remitente, u.nombre as remitente_nombre, u.foto_perfil as remitente_foto,
        m.contenido, m.tipo, m.id_reporte_mascota, rm.nombre as reporte_nombre,
        (SELECT im.url FROM imagen_mascota im WHERE im.id_reporte_mascota::text = rm.id_reporte_mascota::text LIMIT 1) as reporte_foto,
        m.leido, m.creado_en, u.ultimo_ping
    FROM mensajes m
    JOIN usuarios u ON m.id_remitente::text = u.id_usuario::text
    LEFT JOIN reporte_mascotas rm ON m.id_reporte_mascota::text = rm.id_reporte_mascota::text
    WHERE m.id_chat::text = p_id_chat::text
    ORDER BY m.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- LISTA DE CHATS: Versión con conteo de no leídos y estado online
DROP FUNCTION IF EXISTS fn_obtener_mis_chats_v2(uuid);
CREATE OR REPLACE FUNCTION fn_obtener_mis_chats_v2(p_id_usuario UUID)
RETURNS TABLE (
    id_chat UUID,
    amigo_id UUID,
    amigo_nombre TEXT,
    amigo_foto TEXT,
    amigo_online BOOLEAN,
    ultimo_mensaje_texto TEXT,
    ultimo_mensaje_hora TIMESTAMPTZ,
    enviado_por_mi BOOLEAN,
    mensajes_sin_leer INT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        c.id_chat, u.id_usuario as amigo_id, u.nombre as amigo_nombre, u.foto_perfil as amigo_foto,
        (u.ultimo_ping > NOW() - INTERVAL '5 minutes') as amigo_online,
        m.contenido, m.creado_en, (m.id_remitente::text = p_id_usuario::text),
        (SELECT COUNT(*)::INT FROM mensajes ms WHERE ms.id_chat::text = c.id_chat::text AND ms.id_remitente::text <> p_id_usuario::text AND ms.leido = false) as sin_leer
    FROM chats c
    JOIN usuarios u ON (CASE WHEN c.id_usuario_uno::text = p_id_usuario::text THEN c.id_usuario_dos::text = u.id_usuario::text ELSE c.id_usuario_uno::text = u.id_usuario::text END)
    LEFT JOIN LATERAL (SELECT ms.contenido, ms.creado_en, ms.id_remitente FROM mensajes ms WHERE ms.id_chat::text = c.id_chat::text ORDER BY ms.creado_en DESC LIMIT 1) m ON true
    WHERE (c.id_usuario_uno::text = p_id_usuario::text OR c.id_usuario_dos::text = p_id_usuario::text)
    AND ((c.id_usuario_uno::text = p_id_usuario::text AND c.oculto_por_uno = false) OR (c.id_usuario_dos::text = p_id_usuario::text AND c.oculto_por_dos = false))
    ORDER BY COALESCE(m.creado_en, c.creado_en) DESC;
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 2. MÓDULO DE AMISTAD Y BÚSQUEDA
-- ==========================================

-- AMIGOS: Lista con estado de conexión
CREATE OR REPLACE FUNCTION fn_obtener_amigos_usuario(p_id_usuario UUID)
RETURNS TABLE (id_amistad UUID, id_amigo UUID, nombre TEXT, foto_perfil TEXT, es_online BOOLEAN, ultima_conexion TIMESTAMPTZ) AS $$
BEGIN
    RETURN QUERY
    SELECT a.id_amistad, u.id_usuario as id_amigo, u.nombre, u.foto_perfil, (u.ultimo_ping > NOW() - INTERVAL '5 minutes'), u.ultimo_ping
    FROM amistad a JOIN usuarios u ON (CASE WHEN a.id_solicitante::text = p_id_usuario::text THEN a.id_receptor::text = u.id_usuario::text ELSE a.id_solicitante::text = u.id_usuario::text END)
    WHERE (a.id_solicitante::text = p_id_usuario::text OR a.id_receptor::text = p_id_usuario::text) AND a.estado = 'aceptada'
    ORDER BY (u.ultimo_ping > NOW() - INTERVAL '5 minutes') DESC, u.ultimo_ping DESC;
END;
$$ LANGUAGE plpgsql;

-- BÚSQUEDA: Usuarios cercanos (Geolocalización)
CREATE OR REPLACE FUNCTION fn_buscar_usuarios_cercanos(p_id_usuario_buscando UUID, p_search TEXT, p_limit INT DEFAULT 10)
RETURNS TABLE (id_usuario UUID, nombre TEXT, foto_perfil TEXT, distancia_km FLOAT, ya_son_amigos BOOLEAN) AS $$
DECLARE v_mi_ubicacion GEOGRAPHY;
BEGIN
    SELECT u.ubicacion INTO v_mi_ubicacion FROM usuarios u WHERE u.id_usuario::text = p_id_usuario_buscando::text;
    RETURN QUERY
    SELECT u.id_usuario, u.nombre, u.foto_perfil, ST_Distance(u.ubicacion, v_mi_ubicacion) / 1000.0 as distancia,
           EXISTS (SELECT 1 FROM amistad a WHERE (a.id_solicitante::text = p_id_usuario_buscando::text AND a.id_receptor::text = u.id_usuario::text) OR (a.id_solicitante::text = u.id_usuario::text AND a.id_receptor::text = p_id_usuario_buscando::text)) as amigos
    FROM usuarios u WHERE u.id_usuario::text <> p_id_usuario_buscando::text AND (p_search IS NULL OR u.nombre ILIKE '%' || p_search || '%') AND u.ubicacion IS NOT NULL
    ORDER BY distancia ASC LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 3. MÓDULO DE NOTIFICACIONES
-- ==========================================

DROP FUNCTION IF EXISTS fn_obtener_notificaciones_usuario(uuid, integer, integer);
CREATE OR REPLACE FUNCTION fn_obtener_notificaciones_usuario(p_id_usuario UUID, p_limit INT DEFAULT 20, p_offset INT DEFAULT 0)
RETURNS TABLE (total_count BIGINT, total_unreads BIGINT, id_notificacion UUID, tipo TEXT, mensaje TEXT, entidad_tipo TEXT, id_entidad UUID, leido BOOLEAN, creado_en TIMESTAMPTZ, actor_nombre TEXT, actor_foto TEXT) AS $$
DECLARE v_total_unreads BIGINT; v_total_count BIGINT;
BEGIN
    SELECT COUNT(*) INTO v_total_unreads FROM notificacions WHERE notificacions.id_usuario::text = p_id_usuario::text AND notificacions.leido = false AND notificacions.esta_eliminado = false;
    SELECT COUNT(*) INTO v_total_count FROM notificacions WHERE notificacions.id_usuario::text = p_id_usuario::text AND notificacions.esta_eliminado = false;
    RETURN QUERY
    SELECT v_total_count, v_total_unreads, n.id_notificacion, n.tipo, n.mensaje, n.entidad_tipo, n.id_entidad, n.leido, n.creado_en, u.nombre, u.foto_perfil
    FROM notificacions n LEFT JOIN usuarios u ON n.id_actor::text = u.id_usuario::text WHERE n.id_usuario::text = p_id_usuario::text AND n.esta_eliminado = false
    ORDER BY n.creado_en DESC LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 4. MÓDULO DE REPORTES Y MAPA
-- ==========================================

CREATE OR REPLACE FUNCTION fn_crear_reporte(p_id_usuario UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT, p_estado INT, p_lat FLOAT, p_lng FLOAT, p_direccion TEXT, p_radio FLOAT, p_fecha_avistamiento TEXT, p_hora_avistamiento TEXT, p_departamento TEXT, p_provincia TEXT, p_distrito TEXT, p_caracteristicas JSONB, p_imagenes TEXT[])
RETURNS UUID AS $$
DECLARE v_id_reporte UUID := gen_random_uuid();
BEGIN
    INSERT INTO reporte_mascotas (id_reporte_mascota, id_usuario, id_especie, id_raza, nombre, descripcion, estado, ubicacion, latitud, longitud, direccion, radio, fecha_avistamiento, hora_avistamiento, departamento, provincia, distrito, caracteristicas, creado_en, actualizado_en)
    VALUES (v_id_reporte, p_id_usuario, p_id_especie, p_id_raza, p_nombre, p_descripcion, p_estado, ST_SetSRID(ST_Point(p_lng, p_lat), 4326), p_lat, p_lng, p_direccion, p_radio, p_fecha_avistamiento, p_hora_avistamiento, p_departamento, p_provincia, p_distrito, p_caracteristicas, NOW(), NOW());
    IF p_imagenes IS NOT NULL THEN
        INSERT INTO imagen_mascota (id_imagen_mascota, id_reporte_mascota, url, es_principal, creado_en)
        SELECT gen_random_uuid(), v_id_reporte, img_url, (ordinality = 1), NOW() FROM unnest(p_imagenes) WITH ORDINALITY AS img_url;
    END IF;
    RETURN v_id_reporte;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_actualizar_reporte(p_id_reporte UUID, p_id_especie UUID, p_id_raza UUID, p_nombre TEXT, p_descripcion TEXT, p_estado INT, p_lat FLOAT, p_lng FLOAT, p_direccion TEXT, p_radio FLOAT, p_fecha_avistamiento TEXT, p_hora_avistamiento TEXT, p_departamento TEXT, p_provincia TEXT, p_distrito TEXT, p_caracteristicas JSONB, p_imagenes TEXT[], p_esta_archivado BOOLEAN)
RETURNS VOID AS $$
BEGIN
    UPDATE reporte_mascotas SET id_especie = p_id_especie, id_raza = p_id_raza, nombre = p_nombre, descripcion = p_descripcion, estado = p_estado, ubicacion = ST_SetSRID(ST_Point(p_lng, p_lat), 4326), latitud = p_lat, longitud = p_lng, direccion = p_direccion, radio = p_radio, fecha_avistamiento = p_fecha_avistamiento, hora_avistamiento = p_hora_avistamiento, departamento = p_departamento, provincia = p_provincia, distrito = p_distrito, caracteristicas = p_caracteristicas, esta_archivado = p_esta_archivado, actualizado_en = NOW() WHERE id_reporte_mascota::text = p_id_reporte::text;
    IF p_imagenes IS NOT NULL AND array_length(p_imagenes, 1) > 0 THEN
        DELETE FROM imagen_mascota WHERE id_reporte_mascota = p_id_reporte;
        INSERT INTO imagen_mascota (id_imagen_mascota, id_reporte_mascota, url, es_principal, creado_en)
        SELECT gen_random_uuid(), p_id_reporte, img_url, (ordinality = 1), NOW() FROM unnest(p_imagenes) WITH ORDINALITY AS img_url;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_obtener_puntos_mapa(p_lat_min FLOAT, p_lat_max FLOAT, p_lng_min FLOAT, p_lng_max FLOAT, p_estado INT DEFAULT NULL, p_id_especie UUID DEFAULT NULL)
RETURNS TABLE (id_reporte_mascota UUID, nombre TEXT, estado INT, latitud FLOAT, longitud FLOAT, id_especie UUID, foto_principal TEXT) AS $$
BEGIN
    RETURN QUERY SELECT rm.id_reporte_mascota, rm.nombre, rm.estado, ST_Y(rm.ubicacion::geometry) as latitud, ST_X(rm.ubicacion::geometry) as longitud, rm.id_especie, (SELECT im.url FROM imagen_mascota im WHERE im.id_reporte_mascota::text = rm.id_reporte_mascota::text LIMIT 1)
    FROM reporte_mascotas rm WHERE rm.esta_archivado = false AND (p_estado IS NULL OR rm.estado = p_estado) AND (p_id_especie IS NULL OR rm.id_especie::text = p_id_especie::text) AND rm.ubicacion && ST_MakeEnvelope(p_lng_min, p_lat_min, p_lng_max, p_lat_max, 4326);
END;
$$ LANGUAGE plpgsql;

-- ==========================================
-- 5. MÓDULO DE COMENTARIOS
-- ==========================================

CREATE OR REPLACE FUNCTION fn_obtener_comentarios_reporte(p_id_reporte UUID, p_id_usuario_actual UUID DEFAULT NULL)
RETURNS TABLE (id_comentario UUID, id_reporte_mascota UUID, id_usuario UUID, id_comentario_padre UUID, contenido TEXT, creado_en TIMESTAMPTZ, esta_eliminado BOOLEAN, u_nombre TEXT, u_foto_perfil TEXT, total_likes BIGINT, is_liked BOOLEAN, nivel INT) AS $$

BEGIN
    RETURN QUERY
    WITH RECURSIVE comentarios_tree AS (
        SELECT c.id_comentario, c.id_reporte_mascota, c.id_usuario, c.id_comentario_padre, c.contenido, c.creado_en, c.esta_eliminado, 0 as nivel
        FROM comentario_reportes c WHERE c.id_reporte_mascota = p_id_reporte AND c.id_comentario_padre IS NULL AND c.esta_eliminado = false
        UNION ALL
        SELECT c.id_comentario, c.id_reporte_mascota, c.id_usuario, c.id_comentario_padre, c.contenido, c.creado_en, c.esta_eliminado, ct.nivel + 1
        FROM comentario_reportes c INNER JOIN comentarios_tree ct ON c.id_comentario_padre = ct.id_comentario WHERE c.esta_eliminado = false
    )
    SELECT ct.id_comentario, ct.id_reporte_mascota, ct.id_usuario, ct.id_comentario_padre, ct.contenido, ct.creado_en, ct.esta_eliminado, u.nombre, u.foto_perfil, (SELECT COUNT(*) FROM like_comentarios lc WHERE lc.id_comentario = ct.id_comentario), EXISTS(SELECT 1 FROM like_comentarios lu WHERE lu.id_comentario = ct.id_comentario AND lu.id_usuario = p_id_usuario_actual), ct.nivel
    FROM comentarios_tree ct LEFT JOIN usuarios u ON ct.id_usuario = u.id_usuario ORDER BY ct.creado_en DESC, ct.nivel ASC;
END;

$$ LANGUAGE plpgsql;
