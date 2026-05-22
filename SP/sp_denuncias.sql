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
