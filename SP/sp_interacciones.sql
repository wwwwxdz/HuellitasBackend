-- ==========================================
-- 6. MÓDULO DE INTERACCIONES (LIKES CON IDENTIDAD SEPARADA PERSONA / ORGANIZACIÓN)
-- ==========================================

DO $$
DECLARE r RECORD;
BEGIN
    FOR r IN
        SELECT oid::regprocedure::text AS sig
        FROM pg_proc
        WHERE proname IN ('fn_toggle_like_reporte', 'fn_toggle_like_comentario')
          AND pronamespace = 'public'::regnamespace
    LOOP
        EXECUTE 'DROP FUNCTION IF EXISTS ' || r.sig;
    END LOOP;
END $$;

-- TOGGLE LIKE REPORTE: Atómico, separado por identidad (persona: id_organizacion IS NULL, organización: id_organizacion = p_id_organizacion)
CREATE OR REPLACE FUNCTION fn_toggle_like_reporte(
    p_id_reporte UUID,
    p_id_usuario UUID,
    p_id_organizacion UUID DEFAULT NULL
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
    IF p_id_organizacion IS NULL THEN
        DELETE FROM like_reportes
        WHERE id_reporte_mascota = p_id_reporte
          AND id_usuario = p_id_usuario
          AND id_organizacion IS NULL;
    ELSE
        DELETE FROM like_reportes
        WHERE id_reporte_mascota = p_id_reporte
          AND id_organizacion = p_id_organizacion;
    END IF;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;

    IF v_deleted > 0 THEN
        UPDATE reporte_mascotas
        SET total_likes = GREATEST(COALESCE(total_likes, 0) - 1, 0)
        WHERE id_reporte_mascota = p_id_reporte
        RETURNING total_likes::INT INTO v_total;

        RETURN QUERY SELECT COALESCE(v_total, 0), false;
        RETURN;
    END IF;

    IF p_id_organizacion IS NULL THEN
        INSERT INTO like_reportes (id_like, id_reporte_mascota, id_usuario, id_organizacion, creado_en)
        VALUES (gen_random_uuid(), p_id_reporte, p_id_usuario, NULL, NOW())
        ON CONFLICT (id_usuario, id_reporte_mascota) WHERE id_organizacion IS NULL DO NOTHING;
    ELSE
        INSERT INTO like_reportes (id_like, id_reporte_mascota, id_usuario, id_organizacion, creado_en)
        VALUES (gen_random_uuid(), p_id_reporte, p_id_usuario, p_id_organizacion, NOW())
        ON CONFLICT (id_organizacion, id_reporte_mascota) WHERE id_organizacion IS NOT NULL DO NOTHING;
    END IF;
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

-- TOGGLE LIKE COMENTARIO: Atómico, separado por identidad (persona / organización)
CREATE OR REPLACE FUNCTION fn_toggle_like_comentario(
    p_id_comentario UUID,
    p_id_usuario UUID,
    p_id_organizacion UUID DEFAULT NULL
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

    IF p_id_organizacion IS NULL THEN
        DELETE FROM like_comentarios
        WHERE id_comentario = p_id_comentario
          AND id_usuario = p_id_usuario
          AND id_organizacion IS NULL;
    ELSE
        DELETE FROM like_comentarios
        WHERE id_comentario = p_id_comentario
          AND id_organizacion = p_id_organizacion;
    END IF;
    GET DIAGNOSTICS v_deleted = ROW_COUNT;

    IF v_deleted > 0 THEN
        SELECT COUNT(*)::INT INTO v_total
        FROM like_comentarios
        WHERE id_comentario = p_id_comentario;

        RETURN QUERY SELECT COALESCE(v_total, 0), false;
        RETURN;
    END IF;

    IF p_id_organizacion IS NULL THEN
        INSERT INTO like_comentarios (id_like, id_comentario, id_usuario, id_organizacion, creado_en)
        VALUES (gen_random_uuid(), p_id_comentario, p_id_usuario, NULL, NOW())
        ON CONFLICT (id_usuario, id_comentario) WHERE id_organizacion IS NULL DO NOTHING;
    ELSE
        INSERT INTO like_comentarios (id_like, id_comentario, id_usuario, id_organizacion, creado_en)
        VALUES (gen_random_uuid(), p_id_comentario, p_id_usuario, p_id_organizacion, NOW())
        ON CONFLICT (id_organizacion, id_comentario) WHERE id_organizacion IS NOT NULL DO NOTHING;
    END IF;

    SELECT COUNT(*)::INT INTO v_total
    FROM like_comentarios
    WHERE id_comentario = p_id_comentario;

    RETURN QUERY SELECT COALESCE(v_total, 0), true;
END;
$$ LANGUAGE plpgsql;
