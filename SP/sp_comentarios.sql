-- ==========================================
-- 5. MÓDULO DE COMENTARIOS
-- ==========================================

-- OBTENER COMENTARIOS: Pagina comentarios raíz (DESC) e incluye todo su árbol de respuestas (ASC)
DROP FUNCTION IF EXISTS fn_obtener_comentarios_reporte(uuid, uuid, integer, integer);
DROP FUNCTION IF EXISTS fn_obtener_comentarios_reporte(uuid, uuid);

CREATE OR REPLACE FUNCTION fn_obtener_comentarios_reporte(
    p_id_reporte UUID,
    p_id_usuario_actual UUID,
    p_limit INT DEFAULT 20,
    p_offset INT DEFAULT 0
)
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
#variable_conflict use_column
DECLARE
    v_total BIGINT;
BEGIN
    -- Total de comentarios raíz activos (para paginación real del hilo)
    SELECT COUNT(*) INTO v_total
    FROM comentario_reportes cr
    WHERE cr.id_reporte_mascota = p_id_reporte
      AND cr.id_comentario_padre IS NULL
      AND cr.esta_eliminado = false;

    RETURN QUERY
    WITH RECURSIVE raices AS (
        SELECT cr.id_comentario
        FROM comentario_reportes cr
        WHERE cr.id_reporte_mascota = p_id_reporte
          AND cr.id_comentario_padre IS NULL
          AND cr.esta_eliminado = false
        ORDER BY cr.creado_en DESC
        LIMIT p_limit OFFSET p_offset
    ),
    hilo AS (
        SELECT cr.*
        FROM comentario_reportes cr
        JOIN raices r ON r.id_comentario = cr.id_comentario

        UNION ALL

        SELECT hijo.*
        FROM comentario_reportes hijo
        JOIN hilo h ON hijo.id_comentario_padre = h.id_comentario
        WHERE hijo.esta_eliminado = false
    )
    SELECT
        v_total,
        h.id_comentario,
        u.id_usuario,
        h.id_comentario_padre,
        COALESCE(u.nombre, '')::TEXT,
        COALESCE(u.foto_perfil, '')::TEXT,
        h.contenido,
        h.creado_en,
        (SELECT COUNT(*)::INT FROM like_comentarios lc WHERE lc.id_comentario = h.id_comentario),
        (SELECT COUNT(*)::INT FROM comentario_reportes cr2 WHERE cr2.id_comentario_padre = h.id_comentario AND cr2.esta_eliminado = false),
        CASE
            WHEN p_id_usuario_actual IS NOT NULL THEN
                EXISTS(SELECT 1 FROM like_comentarios lc WHERE lc.id_comentario = h.id_comentario AND lc.id_usuario = p_id_usuario_actual)
            ELSE false
        END,
        ARRAY(SELECT ic.url FROM imagen_comentarios ic WHERE ic.id_comentario = h.id_comentario)
    FROM hilo h
    JOIN usuarios u ON h.id_usuario = u.id_usuario
    ORDER BY
        (h.id_comentario_padre IS NOT NULL) ASC,
        CASE WHEN h.id_comentario_padre IS NULL THEN h.creado_en END DESC,
        h.creado_en ASC;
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
    SELECT nombre, foto_perfil INTO v_nombre, v_foto FROM usuarios WHERE id_usuario = p_id_usuario;

    INSERT INTO comentario_reportes (id_comentario, id_reporte_mascota, id_usuario, id_comentario_padre, contenido, creado_en, esta_eliminado)
    VALUES (v_id_comentario, p_id_reporte, p_id_usuario, p_id_padre, p_contenido, v_creado_en, false);

    IF p_imagenes IS NOT NULL AND array_length(p_imagenes, 1) > 0 THEN
        FOREACH v_img IN ARRAY p_imagenes LOOP
            INSERT INTO imagen_comentarios (id_imagen_comentario, id_comentario, url, creado_en)
            VALUES (gen_random_uuid(), v_id_comentario, v_img, v_creado_en);
        END LOOP;
    END IF;

    UPDATE reporte_mascotas
    SET total_comentarios = (SELECT COUNT(*) FROM comentario_reportes WHERE id_reporte_mascota = p_id_reporte AND esta_eliminado = false)
    WHERE id_reporte_mascota = p_id_reporte;

    RETURN QUERY SELECT v_id_comentario, v_creado_en, COALESCE(v_nombre, '')::TEXT, COALESCE(v_foto, '')::TEXT;
END;
$$ LANGUAGE plpgsql;

-- ELIMINAR COMENTARIO (Lógico): Verifica autoría (si p_id_usuario no es NULL) y limpia subárbol de respuestas
DROP FUNCTION IF EXISTS fn_eliminar_comentario(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_eliminar_comentario(
    p_id_comentario UUID,
    p_id_usuario UUID
)
RETURNS BOOLEAN AS $$
DECLARE
    v_id_reporte UUID;
BEGIN
    SELECT id_reporte_mascota INTO v_id_reporte
    FROM comentario_reportes
    WHERE id_comentario = p_id_comentario
      AND esta_eliminado = false
      AND (p_id_usuario IS NULL OR id_usuario = p_id_usuario);

    IF v_id_reporte IS NULL THEN
        RETURN false;
    END IF;

    WITH RECURSIVE subarbol AS (
        SELECT id_comentario
        FROM comentario_reportes
        WHERE id_comentario = p_id_comentario

        UNION ALL

        SELECT cr.id_comentario
        FROM comentario_reportes cr
        JOIN subarbol s ON cr.id_comentario_padre = s.id_comentario
        WHERE cr.esta_eliminado = false
    )
    UPDATE comentario_reportes
    SET esta_eliminado = true,
        actualizado_en = NOW()
    WHERE id_comentario IN (SELECT id_comentario FROM subarbol);

    UPDATE reporte_mascotas
    SET total_comentarios = (SELECT COUNT(*) FROM comentario_reportes WHERE id_reporte_mascota = v_id_reporte AND esta_eliminado = false)
    WHERE id_reporte_mascota = v_id_reporte;

    RETURN true;
END;
$$ LANGUAGE plpgsql;
