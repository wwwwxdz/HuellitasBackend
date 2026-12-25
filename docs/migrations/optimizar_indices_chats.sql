-- Migración: Índices optimizados para chats, mensajes y bloqueos

-- 1. Índice compuesto para paginar mensajes y acelerar el último mensaje de cada chat
CREATE INDEX IF NOT EXISTS idx_mensajes_chat_creado
    ON public.mensajes (id_chat, creado_en DESC);

-- 2. Índice parcial para conteos y marcado de mensajes no leídos
CREATE INDEX IF NOT EXISTS idx_mensajes_no_leidos
    ON public.mensajes (id_chat, id_remitente)
    WHERE leido = false;

-- 3. Índices de participantes en chats
CREATE INDEX IF NOT EXISTS idx_chats_usuario_uno
    ON public.chats (id_usuario_uno);

CREATE INDEX IF NOT EXISTS idx_chats_usuario_dos
    ON public.chats (id_usuario_dos);

-- 4. Índice para verificar bloqueos entre usuarios en ambos sentidos
CREATE INDEX IF NOT EXISTS idx_usuario_bloqueados_par
    ON public.usuario_bloqueados (id_usuario_que_bloquea, id_usuario_que_es_bloqueado);
