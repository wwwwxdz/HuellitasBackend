-- =============================================================================
-- SEED INICIAL: ROLES Y USUARIO PRINCIPAL
-- Generado para insertar los roles requeridos y crear el usuario inicial de acceso
-- =============================================================================

-- 1. Insertar Roles por Defecto (resuelve el error de la FK usuarios_id_role_fkey)
-- Permisos utiliza el formato JSONB de PermisoList '[]'::jsonb
INSERT INTO public.roles (id_role, nombre, slug, descripcion, permisos, color)
VALUES 
    ('a0000000-0000-0000-0000-000000000001', 'Administrador', 'admin', 'Acceso total al sistema', '[]'::jsonb, '#ef4444'),
    ('b0000000-0000-0000-0000-000000000003', 'Moderador', 'moderator', 'Gestión de reportes y denuncias', '[]'::jsonb, '#f59e0b'),
    ('c0000000-0000-0000-0000-000000000002', 'Usuario', 'user', 'Usuario estándar de la red', '[{"vista":"reportes","acciones":["leer","crear"]},{"vista":"comentarios","acciones":["leer","crear"]}]'::jsonb, '#6366f1')
ON CONFLICT (slug) DO UPDATE 
SET nombre = EXCLUDED.nombre,
    permisos = EXCLUDED.permisos;

-- 2. Insertar / Actualizar Usuario Principal (furinalove@huellitas.com)
INSERT INTO public.usuarios (
    id_usuario,
    nombre,
    email,
    telefono,
    password,
    id_role,
    is_verificado,
    dni_verificado,
    permisos,
    esta_baneado
)
VALUES (
    gen_random_uuid(),
    'Furina Admin',
    'furinalove@huellitas.com',
    '999999999',
    '$2a$10$9YHHCFo35HW0FhKPa4DohurHiMlbmabjCB7/A4YG6llbdygyM2QWu', -- Hash bcrypt verificado para "jesusdl11"
    'a0000000-0000-0000-0000-000000000001', -- Rol Administrador
    true,
    true,
    '[]'::jsonb,
    false
)
ON CONFLICT (email) DO UPDATE 
SET password = EXCLUDED.password,
    id_role = EXCLUDED.id_role,
    is_verificado = true;
