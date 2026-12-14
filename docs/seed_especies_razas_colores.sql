-- =============================================================================
-- SEED DE ESPECIES, RAZAS Y COLORES REALES
-- Script para popular la base de datos con datos reales de mascotas
-- =============================================================================

-- ==========================================
-- 1. ESPECIES
-- ==========================================
INSERT INTO public.especies (id_especie, nombre)
VALUES 
    ('10000000-0000-0000-0000-000000000001', 'Perro'),
    ('10000000-0000-0000-0000-000000000002', 'Gato'),
    ('10000000-0000-0000-0000-000000000003', 'Ave'),
    ('10000000-0000-0000-0000-000000000004', 'Conejo'),
    ('10000000-0000-0000-0000-000000000005', 'Hámster / Roedor'),
    ('10000000-0000-0000-0000-000000000006', 'Otro')
ON CONFLICT (nombre) DO UPDATE SET nombre = EXCLUDED.nombre;


-- ==========================================
-- 2. RAZAS DE PERROS
-- ==========================================
INSERT INTO public.razas (id_raza, id_especie, nombre)
VALUES 
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Mestizo / Criollo'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Labrador Retriever'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Golden Retriever'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Pastor Alemán'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Bulldog Francés'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Bulldog Inglés'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Poodle / Caniche'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Beagle'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Chihuahua'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Pug / Carlino'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Boxer'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Rottweiler'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Dachshund / Salchicha'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Siberian Husky'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Shih Tzu'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Yorkshire Terrier'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Schnauzer'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Doberman'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Pitbull Terrier'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Border Collie'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000001', 'Perro Sin Pelo del Perú');


-- ==========================================
-- 3. RAZAS DE GATOS
-- ==========================================
INSERT INTO public.razas (id_raza, id_especie, nombre)
VALUES 
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Mestizo / Común Europeo'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Siamés'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Persa'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Maine Coon'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Bengalí'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Sphynx / Esfinge'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Ragdoll'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'British Shorthair'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Angora Turco'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000002', 'Russian Blue / Azul Ruso');


-- ==========================================
-- 4. RAZAS DE AVES, CONEJOS Y OTROS
-- ==========================================
INSERT INTO public.razas (id_raza, id_especie, nombre)
VALUES 
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000003', 'Perico Australiano'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000003', 'Ninfa / Calopsita'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000003', 'Canario'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000003', 'Loro'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000004', 'Conejo Cabeza de León'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000004', 'Conejo Belier / Orejas Caídas'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000004', 'Conejo Enano'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000005', 'Hámster Sirio'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000005', 'Hámster Ruso'),
    (gen_random_uuid(), '10000000-0000-0000-0000-000000000005', 'Cuy / Cobaya');


-- ==========================================
-- 5. COLORES REALES DE MASCOTAS CON HEX
-- ==========================================
INSERT INTO public.colores (id_color, nombre, hex)
VALUES 
    (gen_random_uuid(), 'Negro', '#000000'),
    (gen_random_uuid(), 'Blanco', '#FFFFFF'),
    (gen_random_uuid(), 'Marrón / Café', '#8B4513'),
    (gen_random_uuid(), 'Gris / Plateado', '#808080'),
    (gen_random_uuid(), 'Crema / Beige', '#F5DEB3'),
    (gen_random_uuid(), 'Naranja / Caramelo', '#E67E22'),
    (gen_random_uuid(), 'Dorado', '#DAA520'),
    (gen_random_uuid(), 'Manchado / Bicolor', '#34495E'),
    (gen_random_uuid(), 'Tricolor / Calicó', '#D2691E'),
    (gen_random_uuid(), 'Atigrado / Brindle', '#8B5A2B')
ON CONFLICT (nombre) DO UPDATE SET hex = EXCLUDED.hex;
