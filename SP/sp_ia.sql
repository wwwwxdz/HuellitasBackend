-- ==========================================
-- 9. MÓDULO DE INTELIGENCIA ARTIFICIAL (IA)
-- ==========================================

-- BÚSQUEDA DE MATCHES POR IA (pgvector): Retorna los reportes más coincidentes por embedding
DROP FUNCTION IF EXISTS fn_buscar_coincidencias_ia(vector, integer, double precision);
CREATE OR REPLACE FUNCTION fn_buscar_coincidencias_ia(
    p_embedding vector,
    p_limite integer DEFAULT 5,
    p_umbral_similitud double precision DEFAULT 0.70
)
RETURNS TABLE(
    id_reporte_mascota uuid,
    id_imagen_mascota uuid,
    url_imagen text,
    nombre_mascota text,
    similitud double precision
) SECURITY DEFINER AS $$
BEGIN
    RETURN QUERY
    SELECT 
        r.id_reporte_mascota,
        im.id_imagen_mascota,
        im.url AS url_imagen,
        r.nombre AS nombre_mascota,
        -- La distancia del coseno es (1 - similitud), por lo tanto la similitud es (1 - distancia)
        (1 - (im.embedding <=> p_embedding))::double precision AS similitud
    FROM imagen_mascota im
    JOIN reporte_mascotas r ON r.id_reporte_mascota = im.id_reporte_mascota
    WHERE r.eliminado = 0
      AND (1 - (im.embedding <=> p_embedding)) >= p_umbral_similitud
    ORDER BY im.embedding <=> p_embedding ASC -- Menor distancia <=> significa mayor similitud
    LIMIT p_limite;
END;
$$ LANGUAGE plpgsql;
