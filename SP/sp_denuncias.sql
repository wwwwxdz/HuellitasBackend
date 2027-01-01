-- ==========================================
-- 8. MÓDULO DE DENUNCIAS
-- ==========================================

-- Evitar denuncias duplicadas del mismo usuario sobre el mismo objetivo en el último mes
DROP FUNCTION IF EXISTS fn_existe_denuncia_reciente(UUID, VARCHAR, UUID);
CREATE OR REPLACE FUNCTION fn_existe_denuncia_reciente(
    p_id_denunciante UUID,
    p_tipo_objetivo VARCHAR,
    p_id_objetivo UUID
)
RETURNS BOOLEAN AS $$
DECLARE
    v_existe BOOLEAN;
BEGIN
    SELECT EXISTS (
        SELECT 1 
        FROM denuncia 
        WHERE id_denunciante = p_id_denunciante
          AND tipo_objetivo = p_tipo_objetivo
          AND id_objetivo = p_id_objetivo
          AND creado_en >= NOW() - INTERVAL '1 month'
    ) INTO v_existe;
    
    RETURN v_existe;
END;
$$ LANGUAGE plpgsql;

-- Índice compuesto para acelerar las búsquedas de duplicidad y filtros comunes
CREATE INDEX IF NOT EXISTS idx_denuncia_duplicados 
ON denuncia (id_denunciante, tipo_objetivo, id_objetivo, creado_en DESC);

-- ENRIQUECER DENUNCIAS EN BATCH: Resuelve nombre, imagen y autor del objetivo para una página
-- entera de denuncias en 1 solo viaje (elimina N+1 de 60-200 queries en el Panel Admin).
DROP FUNCTION IF EXISTS fn_enriquecer_denuncias(uuid[]);
CREATE OR REPLACE FUNCTION fn_enriquecer_denuncias(p_ids UUID[])
RETURNS TABLE (
    id_denuncia UUID,
    objetivo_nombre TEXT,
    objetivo_imagen TEXT,
    objetivo_usuario_id UUID,
    objetivo_usuario_nombre TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        d.id_denuncia,
        CASE
            WHEN d.tipo_objetivo = 'perfil' THEN COALESCE(u_obj.nombre, '')::TEXT
            WHEN d.tipo_objetivo = 'reporte' THEN
                CASE
                    WHEN rm.id_reporte_mascota IS NOT NULL THEN COALESCE(rm.nombre, '')::TEXT
                    WHEN u_obj.id_usuario IS NOT NULL THEN ('Reporte de ' || COALESCE(u_obj.nombre, ''))::TEXT
                    ELSE ''::TEXT
                END
            WHEN d.tipo_objetivo = 'comentario' THEN
                CASE WHEN cm.id_comentario IS NOT NULL THEN ('Comentario de ' || COALESCE(u_cm.nombre, ''))::TEXT ELSE ''::TEXT END
            WHEN d.tipo_objetivo = 'chat' THEN
                CASE WHEN ch.id_chat IS NOT NULL THEN ('Chat con ' || COALESCE(u_ch.nombre, ''))::TEXT ELSE ''::TEXT END
            ELSE ''::TEXT
        END AS objetivo_nombre,
        CASE
            WHEN d.tipo_objetivo = 'perfil' THEN COALESCE(u_obj.foto_perfil, '')::TEXT
            WHEN d.tipo_objetivo = 'reporte' THEN
                CASE
                    WHEN rm.id_reporte_mascota IS NOT NULL THEN COALESCE(rm_img.url, '')::TEXT
                    ELSE COALESCE(u_obj.foto_perfil, '')::TEXT
                END
            WHEN d.tipo_objetivo = 'comentario' THEN COALESCE(u_cm.foto_perfil, '')::TEXT
            WHEN d.tipo_objetivo = 'chat' THEN COALESCE(u_ch.foto_perfil, '')::TEXT
            ELSE ''::TEXT
        END AS objetivo_imagen,
        CASE
            WHEN d.tipo_objetivo = 'perfil' THEN u_obj.id_usuario
            WHEN d.tipo_objetivo = 'reporte' THEN COALESCE(rm.id_usuario, u_obj.id_usuario)
            WHEN d.tipo_objetivo = 'comentario' THEN cm.id_usuario
            WHEN d.tipo_objetivo = 'chat' THEN u_ch.id_usuario
            ELSE NULL::UUID
        END AS objetivo_usuario_id,
        CASE
            WHEN d.tipo_objetivo = 'perfil' THEN COALESCE(u_obj.nombre, '')::TEXT
            WHEN d.tipo_objetivo = 'reporte' THEN COALESCE(u_rm.nombre, u_obj.nombre, '')::TEXT
            WHEN d.tipo_objetivo = 'comentario' THEN COALESCE(u_cm.nombre, '')::TEXT
            WHEN d.tipo_objetivo = 'chat' THEN COALESCE(u_ch.nombre, '')::TEXT
            ELSE ''::TEXT
        END AS objetivo_usuario_nombre
    FROM denuncia d
    LEFT JOIN usuarios u_obj
        ON d.tipo_objetivo IN ('perfil', 'reporte') AND u_obj.id_usuario = d.id_objetivo
    LEFT JOIN reporte_mascotas rm
        ON d.tipo_objetivo = 'reporte' AND rm.id_reporte_mascota = d.id_objetivo
    LEFT JOIN usuarios u_rm
        ON u_rm.id_usuario = rm.id_usuario
    LEFT JOIN LATERAL (
        SELECT im.url
        FROM imagen_mascota im
        WHERE rm.id_reporte_mascota IS NOT NULL
          AND im.id_reporte_mascota = rm.id_reporte_mascota
          AND im.url <> ''
        ORDER BY im.es_principal DESC, im.creado_en ASC
        LIMIT 1
    ) rm_img ON true
    LEFT JOIN comentario_reportes cm
        ON d.tipo_objetivo = 'comentario' AND cm.id_comentario = d.id_objetivo
    LEFT JOIN usuarios u_cm
        ON u_cm.id_usuario = cm.id_usuario
    LEFT JOIN chats ch
        ON d.tipo_objetivo = 'chat' AND ch.id_chat = d.id_objetivo
    LEFT JOIN usuarios u_ch
        ON ch.id_chat IS NOT NULL
       AND u_ch.id_usuario = CASE WHEN ch.id_usuario_uno = d.id_denunciante THEN ch.id_usuario_dos ELSE ch.id_usuario_uno END
    WHERE d.id_denuncia = ANY(p_ids);
END;
$$ LANGUAGE plpgsql;

-- ENRIQUECER AUDITORÍA DE MODERACIÓN EN BATCH: Resuelve nombre_objetivo en 1 solo viaje (elimina N+1 en /mod/audit-logs)
DROP FUNCTION IF EXISTS fn_enriquecer_moderaciones(uuid[]);
CREATE OR REPLACE FUNCTION fn_enriquecer_moderaciones(p_ids UUID[])
RETURNS TABLE (
    id_moderacion UUID,
    nombre_objetivo TEXT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        m.id_moderacion,
        CASE
            WHEN m.tipo_objetivo = 'usuario' THEN COALESCE(u.nombre, '')::TEXT
            WHEN m.tipo_objetivo = 'reporte' THEN
                CASE
                    WHEN rm.id_reporte_mascota IS NULL THEN ''::TEXT
                    WHEN COALESCE(rm.nombre, '') <> '' THEN rm.nombre::TEXT
                    ELSE 'Mascota sin nombre'::TEXT
                END
            WHEN m.tipo_objetivo = 'comentario' THEN
                CASE
                    WHEN cm.id_comentario IS NULL THEN ''::TEXT
                    WHEN char_length(cm.contenido) > 30 THEN (left(cm.contenido, 30) || '...')::TEXT
                    ELSE cm.contenido::TEXT
                END
            ELSE ''::TEXT
        END AS nombre_objetivo
    FROM registro_moderacions m
    LEFT JOIN usuarios u
        ON m.tipo_objetivo = 'usuario' AND u.id_usuario = m.id_objetivo
    LEFT JOIN reporte_mascotas rm
        ON m.tipo_objetivo = 'reporte' AND rm.id_reporte_mascota = m.id_objetivo
    LEFT JOIN comentario_reportes cm
        ON m.tipo_objetivo = 'comentario' AND cm.id_comentario = m.id_objetivo
    WHERE m.id_moderacion = ANY(p_ids);
END;
$$ LANGUAGE plpgsql;
