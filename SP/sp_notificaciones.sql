-- ==========================================
-- 3. MÓDULO DE NOTIFICACIONES
-- ==========================================

DROP FUNCTION IF EXISTS fn_obtener_notificaciones_usuario(uuid, integer, integer);
CREATE OR REPLACE FUNCTION fn_obtener_notificaciones_usuario(p_id_usuario UUID, p_limit INT DEFAULT 20, p_offset INT DEFAULT 0)
RETURNS TABLE (total_count BIGINT, total_unreads BIGINT, id_notificacion UUID, tipo TEXT, mensaje TEXT, entidad_tipo TEXT, id_entidad UUID, leido BOOLEAN, creado_en TIMESTAMPTZ, actor_nombre TEXT, actor_foto TEXT) AS $$
DECLARE v_total_unreads BIGINT; v_total_count BIGINT;
BEGIN
    SELECT COUNT(*) INTO v_total_unreads FROM notificacions WHERE notificacions.id_usuario = p_id_usuario AND notificacions.leido = false AND notificacions.esta_eliminado = false;
    SELECT COUNT(*) INTO v_total_count FROM notificacions WHERE notificacions.id_usuario = p_id_usuario AND notificacions.esta_eliminado = false;
    RETURN QUERY
    SELECT v_total_count, v_total_unreads, n.id_notificacion, n.tipo, n.mensaje, n.entidad_tipo, n.id_entidad, n.leido, n.creado_en, u.nombre, u.foto_perfil
    FROM notificacions n LEFT JOIN usuarios u ON n.id_actor = u.id_usuario WHERE n.id_usuario = p_id_usuario AND n.esta_eliminado = false
    ORDER BY n.creado_en DESC LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;
