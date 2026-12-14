-- ==========================================
-- 6. MÓDULO DE INTERACCIONES (LIKES Y REACCIONES)
-- ==========================================

-- TOGGLE LIKE REPORTE: Maneja inserción/eliminación y retorna el nuevo conteo
DROP FUNCTION IF EXISTS fn_toggle_like_reporte(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_toggle_like_reporte(
    p_id_reporte UUID,
    p_id_usuario UUID
)
RETURNS TABLE (
    nuevo_total INT,
    esta_likeado BOOLEAN
) AS $$
DECLARE
    v_existe BOOLEAN;
BEGIN
    SELECT EXISTS(SELECT 1 FROM like_reportes WHERE id_reporte_mascota = p_id_reporte AND id_usuario = p_id_usuario) INTO v_existe;

    IF v_existe THEN
        DELETE FROM like_reportes WHERE id_reporte_mascota = p_id_reporte AND id_usuario = p_id_usuario;
        v_existe := false;
    ELSE
        -- No usamos ID autogenerado porque la tabla tiene PK compuesta (id_reporte_mascota, id_usuario)
        INSERT INTO like_reportes (id_reporte_mascota, id_usuario, creado_en)
        VALUES (p_id_reporte, p_id_usuario, NOW());
        v_existe := true;
    END IF;

    -- Actualizar el contador en la tabla principal para lecturas rápidas
    UPDATE reporte_mascotas SET total_likes = (SELECT COUNT(*)::INT FROM like_reportes WHERE id_reporte_mascota = p_id_reporte)
    WHERE id_reporte_mascota = p_id_reporte;

    RETURN QUERY SELECT (SELECT total_likes FROM reporte_mascotas WHERE id_reporte_mascota = p_id_reporte)::INT, v_existe;
END;
$$ LANGUAGE plpgsql;

-- TOGGLE LIKE COMENTARIO
DROP FUNCTION IF EXISTS fn_toggle_like_comentario(uuid, uuid);
CREATE OR REPLACE FUNCTION fn_toggle_like_comentario(
    p_id_comentario UUID,
    p_id_usuario UUID
)
RETURNS TABLE (
    nuevo_total INT,
    esta_likeado BOOLEAN
) AS $$
DECLARE
    v_existe BOOLEAN;
BEGIN
    SELECT EXISTS(SELECT 1 FROM like_comentarios WHERE id_comentario = p_id_comentario AND id_usuario = p_id_usuario) INTO v_existe;

    IF v_existe THEN
        DELETE FROM like_comentarios WHERE id_comentario = p_id_comentario AND id_usuario = p_id_usuario;
        v_existe := false;
    ELSE
        -- No usamos ID autogenerado porque la tabla tiene PK compuesta (id_comentario, id_usuario)
        INSERT INTO like_comentarios (id_comentario, id_usuario, creado_en)
        VALUES (p_id_comentario, p_id_usuario, NOW());
        v_existe := true;
    END IF;

    RETURN QUERY SELECT (SELECT COUNT(*)::INT FROM like_comentarios WHERE id_comentario = p_id_comentario), v_existe;
END;
$$ LANGUAGE plpgsql;
