-- ==========================================
-- 6. MÓDULO DE INTERACCIONES (LIKES Y REACCIONES)
-- ==========================================

-- TOGGLE LIKE REPORTE: Operación atómica sin race conditions y actualización incremental O(1)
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
    v_deleted INT;
    v_inserted INT;
    v_total INT;
BEGIN
    -- 1. Intentar eliminar el like si ya existe (atómico)
    DELETE FROM like_reportes
    WHERE id_reporte_mascota = p_id_reporte
      AND id_usuario = p_id_usuario;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;

    IF v_deleted > 0 THEN
        UPDATE reporte_mascotas
        SET total_likes = GREATEST(COALESCE(total_likes, 0) - 1, 0)
        WHERE id_reporte_mascota = p_id_reporte
        RETURNING total_likes::INT INTO v_total;

        RETURN QUERY SELECT COALESCE(v_total, 0), false;
        RETURN;
    END IF;

    -- 2. Si no existía, insertar de forma idempotente ante doble clic concurrente
    INSERT INTO like_reportes (id_reporte_mascota, id_usuario, creado_en)
    VALUES (p_id_reporte, p_id_usuario, NOW())
    ON CONFLICT (id_usuario, id_reporte_mascota) DO NOTHING;
    GET DIAGNOSTICS v_inserted = ROW_COUNT;

    IF v_inserted > 0 THEN
        UPDATE reporte_mascotas
        SET total_likes = COALESCE(total_likes, 0) + 1
        WHERE id_reporte_mascota = p_id_reporte
        RETURNING total_likes::INT INTO v_total;
    ELSE
        SELECT COALESCE(total_likes, 0)::INT INTO v_total
        FROM reporte_mascotas
        WHERE id_reporte_mascota = p_id_reporte;
    END IF;

    RETURN QUERY SELECT COALESCE(v_total, 0), true;
END;
$$ LANGUAGE plpgsql;

-- TOGGLE LIKE COMENTARIO: Operación atómica sin race conditions (valida que el comentario esté activo)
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
    v_deleted INT;
    v_total INT;
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM comentario_reportes
        WHERE id_comentario = p_id_comentario
          AND esta_eliminado = false
    ) THEN
        RAISE EXCEPTION 'COMENTARIO_NO_ENCONTRADO' USING ERRCODE = 'P0002';
    END IF;

    -- 1. Intentar eliminar el like si ya existe (atómico)
    DELETE FROM like_comentarios
    WHERE id_comentario = p_id_comentario
      AND id_usuario = p_id_usuario;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;

    IF v_deleted > 0 THEN
        SELECT COUNT(*)::INT INTO v_total
        FROM like_comentarios
        WHERE id_comentario = p_id_comentario;

        RETURN QUERY SELECT COALESCE(v_total, 0), false;
        RETURN;
    END IF;

    -- 2. Si no existía, insertar de forma idempotente ante doble clic concurrente
    INSERT INTO like_comentarios (id_comentario, id_usuario, creado_en)
    VALUES (p_id_comentario, p_id_usuario, NOW())
    ON CONFLICT (id_usuario, id_comentario) DO NOTHING;

    SELECT COUNT(*)::INT INTO v_total
    FROM like_comentarios
    WHERE id_comentario = p_id_comentario;

    RETURN QUERY SELECT COALESCE(v_total, 0), true;
END;
$$ LANGUAGE plpgsql;
