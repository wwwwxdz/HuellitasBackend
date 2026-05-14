-- ==========================================
-- 5. MÓDULO DE COMENTARIOS
-- ==========================================

-- OBTENER COMENTARIOS: Con jerarquía y likes
-- Eliminamos versiones antiguas para evitar el error "is not unique"
DROP FUNCTION IF EXISTS fn_obtener_comentarios_reporte(uuid, uuid, integer, integer);

CREATE OR REPLACE FUNCTION fn_obtener_comentarios_reporte(p_id_reporte UUID, p_id_usuario_actual UUID, p_limit INT DEFAULT 20, p_offset INT DEFAULT 0)
RETURNS TABLE (
    total_count BIGINT,
    id_comentario UUID,
    id_usuario UUID,
    id_comentario_padre UUID,
    usuario_nombre TEXT,
    usuario_foto TEXT,
    contenido TEXT,
    creado_en TIMESTAMPTZ,
    calc_likes INT,
    calc_respuestas INT,
    liked_por_usuario BOOLEAN,
    imagenes TEXT[]
) AS $$
DECLARE v_total BIGINT;
BEGIN
    SELECT COUNT(*) INTO v_total FROM comentario_reportes WHERE id_reporte_mascota = p_id_reporte AND esta_eliminado = false;
    RETURN QUERY
    SELECT 
        v_total, cr.id_comentario, u.id_usuario, cr.id_comentario_padre, u.nombre, u.foto_perfil, cr.contenido, cr.creado_en,
        (SELECT COUNT(*)::INT FROM like_comentarios lc WHERE lc.id_comentario = cr.id_comentario),
        (SELECT COUNT(*)::INT FROM comentario_reportes cr2 WHERE cr2.id_comentario_padre = cr.id_comentario AND cr2.esta_eliminado = false),
        CASE WHEN p_id_usuario_actual IS NOT NULL THEN EXISTS(SELECT 1 FROM like_comentarios lc WHERE lc.id_comentario = cr.id_comentario AND lc.id_usuario = p_id_usuario_actual) ELSE false END,
        ARRAY(SELECT ic.url FROM imagen_comentarios ic WHERE ic.id_comentario = cr.id_comentario)
    FROM comentario_reportes cr JOIN usuarios u ON cr.id_usuario = u.id_usuario
    WHERE cr.id_reporte_mascota = p_id_reporte AND cr.esta_eliminado = false
    ORDER BY cr.creado_en DESC LIMIT p_limit OFFSET p_offset;
END;
$$ LANGUAGE plpgsql;

-- CREAR COMENTARIO: Inserta y retorna data completa (incluyendo usuario)
DROP FUNCTION IF EXISTS fn_crear_comentario(uuid, uuid, uuid, text, text[]);
CREATE OR REPLACE FUNCTION fn_crear_comentario(
    p_id_reporte UUID,
    p_id_usuario UUID,
    p_id_padre UUID,
    p_contenido TEXT,
    p_imagenes TEXT[] DEFAULT ARRAY[]::TEXT[]
)
RETURNS TABLE (
    id_comentario UUID, 
    creado_en TIMESTAMPTZ,
    usuario_nombre TEXT,
    usuario_foto TEXT
) AS $$
DECLARE
    v_id_comentario UUID := gen_random_uuid();
    v_creado_en TIMESTAMPTZ := NOW();
    v_nombre TEXT;
    v_foto TEXT;
    v_img TEXT;
BEGIN
    -- Obtener datos del usuario antes de insertar
    SELECT nombre, foto_perfil INTO v_nombre, v_foto FROM usuarios WHERE id_usuario = p_id_usuario;

    INSERT INTO comentario_reportes (id_comentario, id_reporte_mascota, id_usuario, id_comentario_padre, contenido, creado_en, esta_eliminado)
    VALUES (v_id_comentario, p_id_reporte, p_id_usuario, p_id_padre, p_contenido, v_creado_en, false);

    -- Insertar imágenes si existen
    IF p_imagenes IS NOT NULL AND array_length(p_imagenes, 1) > 0 THEN
        FOREACH v_img IN ARRAY p_imagenes LOOP
            INSERT INTO imagen_comentarios (id_imagen_comentario, id_comentario, url, creado_en)
            VALUES (gen_random_uuid(), v_id_comentario, v_img, v_creado_en);
        END LOOP;
    END IF;

    -- Actualizar contador físico en el reporte
    UPDATE reporte_mascotas 
    SET total_comentarios = (SELECT COUNT(*) FROM comentario_reportes WHERE id_reporte_mascota = p_id_reporte AND esta_eliminado = false)
    WHERE id_reporte_mascota = p_id_reporte;

    RETURN QUERY SELECT v_id_comentario, v_creado_en, v_nombre, v_foto;
END;
$$ LANGUAGE plpgsql;

-- ELIMINAR COMENTARIO (Lógico)
DROP FUNCTION IF EXISTS fn_eliminar_comentario(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_eliminar_comentario(
    p_id_comentario UUID,
    p_id_usuario UUID
)
RETURNS VOID AS $$
DECLARE
    v_id_reporte UUID;
BEGIN
    SELECT id_reporte_mascota INTO v_id_reporte FROM comentario_reportes WHERE id_comentario = p_id_comentario;

    UPDATE comentario_reportes SET esta_eliminado = true 
    WHERE id_comentario = p_id_comentario;

    -- Actualizar contador del reporte
    UPDATE reporte_mascotas 
    SET total_comentarios = (SELECT COUNT(*) FROM comentario_reportes WHERE id_reporte_mascota = v_id_reporte AND esta_eliminado = false)
    WHERE id_reporte_mascota = v_id_reporte;
END;
$$ LANGUAGE plpgsql;
