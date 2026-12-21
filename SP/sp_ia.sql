-- ==========================================
-- 9. MÓDULO DE INTELIGENCIA ARTIFICIAL (IA)
-- ==========================================

-- BÚSQUEDA HÍBRIDA DE MATCHES POR IA (pgvector + filtros SQL/PostGIS)
-- Soporta múltiples modelos/dimensiones (ej. 768d y 384d) filtrando por vector_dims
-- y agrupa por reporte para devolver la mejor foto coincidente de cada mascota.
DROP FUNCTION IF EXISTS fn_buscar_coincidencias_ia(vector, integer, double precision);
DROP FUNCTION IF EXISTS fn_buscar_coincidencias_ia(vector, integer, double precision, uuid, integer[], double precision, double precision, double precision);

CREATE OR REPLACE FUNCTION fn_buscar_coincidencias_ia(
    p_embedding vector,
    p_limite integer DEFAULT 10,
    p_umbral_similitud double precision DEFAULT 0.30,
    p_id_especie uuid DEFAULT NULL,
    p_estados integer[] DEFAULT NULL,
    p_lat double precision DEFAULT NULL,
    p_lng double precision DEFAULT NULL,
    p_radio_km double precision DEFAULT NULL
)
RETURNS TABLE(
    id_reporte_mascota uuid,
    id_imagen_mascota uuid,
    url_imagen text,
    nombre_mascota text,
    estado integer,
    id_especie uuid,
    departamento text,
    distrito text,
    distancia_km double precision,
    similitud double precision
) SECURITY DEFINER AS $$
BEGIN
    RETURN QUERY
    WITH mejores_por_reporte AS (
        SELECT DISTINCT ON (r.id_reporte_mascota)
            r.id_reporte_mascota::uuid AS id_reporte_mascota,
            im.id_imagen_mascota::uuid AS id_imagen_mascota,
            im.url::text AS url_imagen,
            COALESCE(r.nombre, '')::text AS nombre_mascota,
            r.estado::integer AS estado,
            r.id_especie::uuid AS id_especie,
            COALESCE(r.departamento, '')::text AS departamento,
            COALESCE(r.distrito, '')::text AS distrito,
            (CASE
                WHEN p_lat IS NOT NULL AND p_lng IS NOT NULL AND r.ubicacion IS NOT NULL THEN
                    ST_Distance(
                        r.ubicacion,
                        ST_SetSRID(ST_MakePoint(p_lng, p_lat), 4326)::geography
                    ) / 1000.0
                ELSE NULL
            END)::double precision AS distancia_km,
            (1 - (im.embedding <=> p_embedding))::double precision AS similitud
        FROM imagen_mascota im
        JOIN reporte_mascotas r ON r.id_reporte_mascota = im.id_reporte_mascota
        WHERE r.eliminado = 0
          AND COALESCE(r.esta_archivado, false) = false
          AND im.embedding IS NOT NULL
          AND vector_dims(im.embedding) = vector_dims(p_embedding)
          AND (p_id_especie IS NULL OR r.id_especie = p_id_especie)
          AND (
              (p_estados IS NULL AND r.estado::integer <> 4)
              OR (p_estados IS NOT NULL AND r.estado::integer = ANY(p_estados))
          )
          AND (
              p_lat IS NULL OR p_lng IS NULL OR p_radio_km IS NULL OR r.ubicacion IS NULL
              OR ST_DWithin(
                  r.ubicacion,
                  ST_SetSRID(ST_MakePoint(p_lng, p_lat), 4326)::geography,
                  p_radio_km * 1000.0
              )
          )
          AND (1 - (im.embedding <=> p_embedding)) >= p_umbral_similitud
        ORDER BY r.id_reporte_mascota, (im.embedding <=> p_embedding) ASC
    )
    SELECT *
    FROM mejores_por_reporte
    ORDER BY similitud DESC
    LIMIT p_limite;
END;
$$ LANGUAGE plpgsql;
