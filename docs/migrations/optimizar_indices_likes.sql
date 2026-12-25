-- Migración: Optimización de índices y sincronización de contadores para el módulo de likes

-- 1. Índice invertido para consultas por reporte (la PK empieza por id_usuario)
CREATE INDEX IF NOT EXISTS idx_like_reportes_id_reporte
    ON public.like_reportes (id_reporte_mascota);

-- 2. Índice compuesto para listar el historial de likes de un usuario ordenado por fecha
CREATE INDEX IF NOT EXISTS idx_like_reportes_usuario_creado
    ON public.like_reportes (id_usuario, creado_en DESC);

-- 3. Índice invertido para consultas de conteo por comentario
CREATE INDEX IF NOT EXISTS idx_like_comentarios_id_comentario
    ON public.like_comentarios (id_comentario);

-- 4. Índice parcial para deduplicación rápida de notificaciones de tipo LIKE
CREATE INDEX IF NOT EXISTS idx_notificacions_dedup_like
    ON public.notificacions (id_usuario, id_actor, id_entidad, creado_en DESC)
    WHERE tipo = 'LIKE';

-- 5. Sincronizar el contador cacheado reporte_mascotas.total_likes con la tabla like_reportes
UPDATE public.reporte_mascotas rm
SET total_likes = COALESCE((
    SELECT COUNT(*)
    FROM public.like_reportes lr
    WHERE lr.id_reporte_mascota = rm.id_reporte_mascota
), 0);
