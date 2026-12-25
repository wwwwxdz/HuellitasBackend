-- Migración: Índices optimizados para comentarios y respuestas

-- 1. Índice parcial para paginar comentarios raíz activos por reporte
CREATE INDEX IF NOT EXISTS idx_comentario_reportes_raices
    ON public.comentario_reportes (id_reporte_mascota, creado_en DESC)
    WHERE esta_eliminado = false AND id_comentario_padre IS NULL;

-- 2. Índice parcial para recorrer hilos/respuestas por comentario padre
CREATE INDEX IF NOT EXISTS idx_comentario_reportes_padre
    ON public.comentario_reportes (id_comentario_padre, creado_en ASC)
    WHERE esta_eliminado = false;
