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
    SELECT CASE WHEN id_usuario_uno = p_id_remitente THEN id_usuario_dos ELSE id_usuario_uno END INTO v_destinatario
    FROM chats WHERE id_chat = p_id_chat;

    INSERT INTO mensajes (id_mensaje, id_chat, id_remitente, contenido, tipo, id_reporte_mascota, leido, creado_en)
    VALUES (v_id_mensaje, p_id_chat, p_id_remitente, p_contenido, p_tipo, p_id_reporte, false, v_creado_en);

    UPDATE chats SET oculto_por_uno = false, oculto_por_dos = false WHERE id_chat = p_id_chat;
    RETURN QUERY SELECT v_id_mensaje, v_destinatario, v_creado_en;
END;
$$ LANGUAGE plpgsql;

-- OBTENER O CREAR CHAT: Serializado por pareja de usuarios para evitar duplicados por concurrencia
DROP FUNCTION IF EXISTS fn_obtener_o_crear_chat(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_obtener_o_crear_chat(p_id_uno UUID, p_id_dos UUID)
RETURNS TABLE (
    id_chat UUID,
    id_usuario_uno UUID,
    id_usuario_dos UUID,
    creado_en TIMESTAMPTZ,
    u1_nombre TEXT,
    u1_foto TEXT,
    u1_ultimo_ping TIMESTAMPTZ,
    u2_nombre TEXT,
    u2_foto TEXT,
    u2_ultimo_ping TIMESTAMPTZ
) AS $$
DECLARE
    v_id_chat UUID;
    v_min_id TEXT := LEAST(p_id_uno::TEXT, p_id_dos::TEXT);
    v_max_id TEXT := GREATEST(p_id_uno::TEXT, p_id_dos::TEXT);
BEGIN
    -- Bloqueo transaccional por pareja ordenada (A-B == B-A) para evitar race condition
    PERFORM pg_advisory_xact_lock(hashtext('chat:' || v_min_id || ':' || v_max_id));

    SELECT c.id_chat INTO v_id_chat
    FROM chats c
    WHERE (c.id_usuario_uno = p_id_uno AND c.id_usuario_dos = p_id_dos)
       OR (c.id_usuario_uno = p_id_dos AND c.id_usuario_dos = p_id_uno)
    LIMIT 1;

    IF v_id_chat IS NULL THEN
        v_id_chat := gen_random_uuid();
        INSERT INTO chats (id_chat, id_usuario_uno, id_usuario_dos, creado_en, oculto_por_uno, oculto_por_dos)
        VALUES (v_id_chat, p_id_uno, p_id_dos, NOW(), false, false);
    ELSE
        UPDATE chats SET oculto_por_uno = false, oculto_por_dos = false WHERE chats.id_chat = v_id_chat;
    END IF;

    RETURN QUERY
    SELECT
        c.id_chat, c.id_usuario_uno, c.id_usuario_dos, c.creado_en,
        u1.nombre::TEXT AS u1_nombre, u1.foto_perfil::TEXT AS u1_foto, u1.ultimo_ping AS u1_ultimo_ping,
        u2.nombre::TEXT AS u2_nombre, u2.foto_perfil::TEXT AS u2_foto, u2.ultimo_ping AS u2_ultimo_ping
    FROM chats c
    JOIN usuarios u1 ON c.id_usuario_uno = u1.id_usuario
    JOIN usuarios u2 ON c.id_usuario_dos = u2.id_usuario
    WHERE c.id_chat = v_id_chat;
END;
$$ LANGUAGE plpgsql;

-- OBTENER MENSAJES: Solo marca como leídos si quien lee es participante real del chat (no moderador)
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
DECLARE
    v_total BIGINT;
    v_es_participante BOOLEAN := false;
BEGIN
    SELECT EXISTS(
        SELECT 1 FROM chats c
        WHERE c.id_chat = p_id_chat
          AND (c.id_usuario_uno = p_id_usuario_leyendo OR c.id_usuario_dos = p_id_usuario_leyendo)
    ) INTO v_es_participante;

    IF v_es_participante THEN
        UPDATE mensajes SET leido = true
        WHERE mensajes.id_chat = p_id_chat
          AND mensajes.id_remitente <> p_id_usuario_leyendo
          AND mensajes.leido = false;
    END IF;

    SELECT COUNT(*) INTO v_total FROM mensajes WHERE mensajes.id_chat = p_id_chat;

    RETURN QUERY
    SELECT
        v_total, m.id_mensaje, m.id_remitente, u.nombre::TEXT AS remitente_nombre, u.foto_perfil::TEXT AS remitente_foto,
        m.contenido, m.tipo, m.id_reporte_mascota, rm.nombre::TEXT AS reporte_nombre,
        (SELECT im.url FROM imagen_mascota im WHERE im.id_reporte_mascota = rm.id_reporte_mascota LIMIT 1)::TEXT AS reporte_foto,
        m.leido, m.creado_en, u.ultimo_ping
    FROM mensajes m
    JOIN usuarios u ON m.id_remitente = u.id_usuario
    LEFT JOIN reporte_mascotas rm ON m.id_reporte_mascota = rm.id_reporte_mascota
    WHERE m.id_chat = p_id_chat
    ORDER BY m.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- LISTA DE CHATS: Con conteo de no leídos y estado online consistente (2 minutos)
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
        c.id_chat, u.id_usuario AS amigo_id, u.nombre::TEXT AS amigo_nombre, u.foto_perfil::TEXT AS amigo_foto,
        (u.ultimo_ping > NOW() - INTERVAL '90 seconds') AS amigo_online,
        m.contenido, m.creado_en, (m.id_remitente = p_id_usuario),
        (SELECT COUNT(*)::INT FROM mensajes ms WHERE ms.id_chat = c.id_chat AND ms.id_remitente <> p_id_usuario AND ms.leido = false) AS sin_leer
    FROM chats c
    JOIN usuarios u ON (CASE WHEN c.id_usuario_uno = p_id_usuario THEN c.id_usuario_dos = u.id_usuario ELSE c.id_usuario_uno = u.id_usuario END)
    LEFT JOIN LATERAL (
        SELECT ms.contenido, ms.creado_en, ms.id_remitente
        FROM mensajes ms
        WHERE ms.id_chat = c.id_chat
        ORDER BY ms.creado_en DESC
        LIMIT 1
    ) m ON true
    WHERE (c.id_usuario_uno = p_id_usuario OR c.id_usuario_dos = p_id_usuario)
      AND ((c.id_usuario_uno = p_id_usuario AND c.oculto_por_uno = false) OR (c.id_usuario_dos = p_id_usuario AND c.oculto_por_dos = false))
    ORDER BY COALESCE(m.creado_en, c.creado_en) DESC;
END;
$$ LANGUAGE plpgsql;

-- OCULTAR CHAT: Identifica qué flag activar según el usuario que solicita
DROP FUNCTION IF EXISTS fn_ocultar_chat(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_ocultar_chat(p_id_chat UUID, p_id_usuario UUID)
RETURNS VOID AS $$
BEGIN
    UPDATE chats
    SET oculto_por_uno = CASE WHEN id_usuario_uno = p_id_usuario THEN true ELSE oculto_por_uno END,
        oculto_por_dos = CASE WHEN id_usuario_dos = p_id_usuario THEN true ELSE oculto_por_dos END
    WHERE id_chat = p_id_chat;
END;
$$ LANGUAGE plpgsql;
