-- ==========================================
-- 3. MÓDULO DE NOTIFICACIONES
-- ==========================================

-- ALERTA DE REPORTE CERCANO: Busca usuarios cuya ubicación + radio cubre la posición del reporte
-- y cuyas preferencias de notificación habilitan alertas cercanas + coinciden con el estado y especie.
DROP FUNCTION IF EXISTS fn_obtener_usuarios_para_alerta_mascota(float, float, uuid);
DROP FUNCTION IF EXISTS fn_obtener_usuarios_para_alerta_mascota(float, float, uuid, integer, uuid);
CREATE OR REPLACE FUNCTION fn_obtener_usuarios_para_alerta_mascota(
    p_lat FLOAT,
    p_lng FLOAT,
    p_id_autor UUID DEFAULT NULL,
    p_estado INT DEFAULT NULL,
    p_id_especie UUID DEFAULT NULL
)
RETURNS TABLE (id_usuario UUID, nombre TEXT, email TEXT, fcm_token TEXT) AS $$
BEGIN
    RETURN QUERY
    SELECT u.id_usuario, u.nombre::TEXT, u.email::TEXT, COALESCE(u.fcm_token, '')::TEXT
    FROM usuarios u
    WHERE u.ubicacion IS NOT NULL
      AND u.radio IS NOT NULL
      AND u.radio > 0
      AND u.esta_baneado = false
      AND (p_id_autor IS NULL OR u.id_usuario != p_id_autor)
      -- Respetar toggle de alertas cercanas (default true si no está configurado)
      AND COALESCE((u.preferencias_notificacion->>'alertas_cercanas')::boolean, true) = true
      -- Filtro opcional por estados de reporte (array vacío o ausente = todos los estados)
      AND (
          p_estado IS NULL
          OR u.preferencias_notificacion->'estados_reporte' IS NULL
          OR jsonb_typeof(u.preferencias_notificacion->'estados_reporte') <> 'array'
          OR jsonb_array_length(u.preferencias_notificacion->'estados_reporte') = 0
          OR (u.preferencias_notificacion->'estados_reporte') @> to_jsonb(p_estado)
      )
      -- Filtro opcional por especies (array vacío o ausente = todas las especies)
      AND (
          p_id_especie IS NULL
          OR u.preferencias_notificacion->'especies_ids' IS NULL
          OR jsonb_typeof(u.preferencias_notificacion->'especies_ids') <> 'array'
          OR jsonb_array_length(u.preferencias_notificacion->'especies_ids') = 0
          OR (u.preferencias_notificacion->'especies_ids') @> to_jsonb(p_id_especie::TEXT)
      )
      AND ST_DWithin(
          u.ubicacion,
          ST_SetSRID(ST_Point(p_lng, p_lat), 4326)::geography,
          u.radio
      );
END;
$$ LANGUAGE plpgsql;

-- MARCAR NOTIFICACIONES COMO LEÍDAS
DROP FUNCTION IF EXISTS fn_marcar_notificaciones_leidas(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_marcar_notificaciones_leidas(
    p_id_usuario UUID,
    p_id_notificacion UUID DEFAULT NULL
)
RETURNS VOID AS $$
BEGIN
    IF p_id_notificacion IS NOT NULL THEN
        UPDATE notificacions SET leido = true, leido_en = NOW()
        WHERE id_notificacion = p_id_notificacion AND id_usuario = p_id_usuario;
    ELSE
        UPDATE notificacions SET leido = true, leido_en = NOW()
        WHERE id_usuario = p_id_usuario AND leido = false;
    END IF;
END;
$$ LANGUAGE plpgsql;

DROP FUNCTION IF EXISTS fn_obtener_notificaciones_usuario(uuid, integer, integer);
CREATE OR REPLACE FUNCTION fn_obtener_notificaciones_usuario(p_id_usuario UUID, p_limit INT DEFAULT 20, p_offset INT DEFAULT 0)
RETURNS TABLE (
    total_count BIGINT,
    total_unreads BIGINT,
    id_notificacion UUID,
    id_actor UUID,
    tipo TEXT,
    mensaje TEXT,
    entidad_tipo TEXT,
    id_entidad UUID,
    leido BOOLEAN,
    creado_en TIMESTAMPTZ,
    actor_nombre TEXT,
    actor_foto TEXT,
    foto_mascota TEXT
) AS $$
DECLARE
    v_total_unreads BIGINT;
    v_total_count BIGINT;
BEGIN
    SELECT
        COUNT(*),
        COUNT(*) FILTER (WHERE notificacions.leido = false)
    INTO v_total_count, v_total_unreads
    FROM notificacions
    WHERE notificacions.id_usuario = p_id_usuario
      AND notificacions.esta_eliminado = false;

    RETURN QUERY
    SELECT
        v_total_count,
        v_total_unreads,
        n.id_notificacion,
        n.id_actor,
        n.tipo,
        n.mensaje,
        n.entidad_tipo,
        n.id_entidad,
        n.leido,
        n.creado_en,
        COALESCE(u.nombre, '')::TEXT,
        COALESCE(u.foto_perfil, '')::TEXT,
        COALESCE(img.url, '')::TEXT AS foto_mascota
    FROM notificacions n
    LEFT JOIN usuarios u ON n.id_actor = u.id_usuario
    LEFT JOIN LATERAL (
        SELECT im.url
        FROM imagen_mascota im
        WHERE n.entidad_tipo = 'REPORTE'
          AND n.id_entidad IS NOT NULL
          AND im.id_reporte_mascota = n.id_entidad
          AND im.url <> ''
        ORDER BY im.es_principal DESC, im.creado_en ASC
        LIMIT 1
    ) img ON true
    WHERE n.id_usuario = p_id_usuario
      AND n.esta_eliminado = false
    ORDER BY n.creado_en DESC
    LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;
