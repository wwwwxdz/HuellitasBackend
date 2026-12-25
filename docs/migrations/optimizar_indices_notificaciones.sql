-- Migración: Índices optimizados para el módulo de notificaciones

-- 1. Índice parcial para el listado paginado de notificaciones activas de un usuario
CREATE INDEX IF NOT EXISTS idx_notificacions_usuario_feed
    ON public.notificacions (id_usuario, creado_en DESC)
    WHERE esta_eliminado = false;

-- 2. Índice parcial para conteos O(log n) de notificaciones no leídas
CREATE INDEX IF NOT EXISTS idx_notificacions_usuario_unread
    ON public.notificacions (id_usuario)
    WHERE leido = false AND esta_eliminado = false;
