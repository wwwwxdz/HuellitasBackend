-- ==========================================
-- 2. MÓDULO DE AMISTAD Y BÚSQUEDA
-- ==========================================

-- AMIGOS: Lista con estado de conexión
DROP FUNCTION IF EXISTS fn_obtener_amigos_usuario(uuid);
CREATE OR REPLACE FUNCTION fn_obtener_amigos_usuario(p_id_usuario UUID)
RETURNS TABLE (id_amistad UUID, id_amigo UUID, nombre TEXT, foto_perfil TEXT, es_online BOOLEAN, ultima_conexion TIMESTAMPTZ) AS $$
BEGIN
    RETURN QUERY
    SELECT a.id_amistad, u.id_usuario as id_amigo, u.nombre, u.foto_perfil, (u.ultimo_ping > NOW() - INTERVAL '90 seconds'), u.ultimo_ping
    FROM amistad a JOIN usuarios u ON (CASE WHEN a.id_solicitante = p_id_usuario THEN a.id_receptor = u.id_usuario ELSE a.id_solicitante = u.id_usuario END)
    WHERE (a.id_solicitante = p_id_usuario OR a.id_receptor = p_id_usuario) AND a.estado = 'aceptada'
    ORDER BY (u.ultimo_ping > NOW() - INTERVAL '90 seconds') DESC, u.ultimo_ping DESC;
END;
$$ LANGUAGE plpgsql;

-- BÚSQUEDA: Usuarios cercanos (Geolocalización)
DROP FUNCTION IF EXISTS fn_buscar_usuarios_cercanos(uuid, text, int);
CREATE OR REPLACE FUNCTION fn_buscar_usuarios_cercanos(p_id_usuario_buscando UUID, p_search TEXT, p_limit INT DEFAULT 10)
RETURNS TABLE (id_usuario UUID, nombre TEXT, foto_perfil TEXT, distancia_km FLOAT, ya_son_amigos BOOLEAN) AS $$
DECLARE v_mi_ubicacion GEOGRAPHY;
BEGIN
    SELECT u.ubicacion INTO v_mi_ubicacion FROM usuarios u WHERE u.id_usuario = p_id_usuario_buscando;
    RETURN QUERY
    SELECT u.id_usuario, u.nombre, u.foto_perfil, ST_Distance(u.ubicacion, v_mi_ubicacion) / 1000.0 as distancia,
           EXISTS (SELECT 1 FROM amistad a WHERE (a.id_solicitante = p_id_usuario_buscando AND a.id_receptor = u.id_usuario) OR (a.id_solicitante = u.id_usuario AND a.id_receptor = p_id_usuario_buscando)) as amigos
    FROM usuarios u WHERE u.id_usuario <> p_id_usuario_buscando AND (p_search IS NULL OR u.nombre ILIKE '%' || p_search || '%') AND u.ubicacion IS NOT NULL
    ORDER BY distancia ASC LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;
