-- Crear tabla de avistamientos
CREATE TABLE IF NOT EXISTS avistamientos (
    id_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_reporte_mascota UUID NOT NULL REFERENCES reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
    id_usuario_informante UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
    latitud NUMERIC,
    longitud NUMERIC,
    radio NUMERIC,
    fecha_avistamiento TEXT,
    hora_avistamiento TEXT,
    ubicacion TEXT,
    descripcion TEXT,
    estado TEXT DEFAULT 'pendiente', -- 'pendiente', 'aceptado', 'rechazado'
    creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    actualizado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Crear tabla de imágenes de avistamiento
CREATE TABLE IF NOT EXISTS imagen_avistamientos (
    id_imagen_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_avistamiento UUID NOT NULL REFERENCES avistamientos(id_avistamiento) ON DELETE CASCADE,
    url TEXT NOT NULL,
    creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
