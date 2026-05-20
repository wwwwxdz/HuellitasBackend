-- Crear tabla para almacenar las comparticiones de reportes
CREATE TABLE IF NOT EXISTS public.compartido_reportes (
    id_compartido UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_usuario UUID NOT NULL REFERENCES public.usuarios(id_usuario) ON DELETE CASCADE,
    id_reporte_mascota UUID NOT NULL REFERENCES public.reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT compartido_usuario_reporte_unique UNIQUE(id_usuario, id_reporte_mascota)
);

-- Crear índices de optimización para las consultas del feed y del perfil
CREATE INDEX IF NOT EXISTS idx_compartido_usuario ON public.compartido_reportes(id_usuario);
CREATE INDEX IF NOT EXISTS idx_compartido_reporte ON public.compartido_reportes(id_reporte_mascota);
