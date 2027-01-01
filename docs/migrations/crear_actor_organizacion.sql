-- Migración: Soporte de identidad separada (Persona vs Organización Aliada) en comentarios y likes
-- Fecha: 2026-12-31

ALTER TABLE comentario_reportes
  ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_comentario_reportes_org
  ON comentario_reportes(id_organizacion) WHERE id_organizacion IS NOT NULL AND esta_eliminado = false;

ALTER TABLE like_reportes
  ADD COLUMN IF NOT EXISTS id_like UUID DEFAULT gen_random_uuid(),
  ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE;
UPDATE like_reportes SET id_like = gen_random_uuid() WHERE id_like IS NULL;
ALTER TABLE like_reportes ALTER COLUMN id_like SET NOT NULL;

DO $$
DECLARE pk_name TEXT; pk_cols TEXT;
BEGIN
  SELECT c.conname, string_agg(a.attname, ',' ORDER BY k.ord)
  INTO pk_name, pk_cols
  FROM pg_constraint c
  JOIN pg_class t ON t.oid = c.conrelid
  JOIN unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord) ON true
  JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = k.attnum
  WHERE t.relname = 'like_reportes' AND c.contype = 'p'
  GROUP BY c.conname;
  IF pk_name IS NOT NULL AND pk_cols <> 'id_like' THEN
    EXECUTE format('ALTER TABLE like_reportes DROP CONSTRAINT %I', pk_name);
    ALTER TABLE like_reportes ADD PRIMARY KEY (id_like);
  ELSIF pk_name IS NULL THEN
    ALTER TABLE like_reportes ADD PRIMARY KEY (id_like);
  END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS uq_like_reportes_personal
  ON like_reportes(id_usuario, id_reporte_mascota) WHERE id_organizacion IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_like_reportes_org
  ON like_reportes(id_organizacion, id_reporte_mascota) WHERE id_organizacion IS NOT NULL;

ALTER TABLE like_comentarios
  ADD COLUMN IF NOT EXISTS id_like UUID DEFAULT gen_random_uuid(),
  ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE;
UPDATE like_comentarios SET id_like = gen_random_uuid() WHERE id_like IS NULL;
ALTER TABLE like_comentarios ALTER COLUMN id_like SET NOT NULL;

DO $$
DECLARE pk_name TEXT; pk_cols TEXT;
BEGIN
  SELECT c.conname, string_agg(a.attname, ',' ORDER BY k.ord)
  INTO pk_name, pk_cols
  FROM pg_constraint c
  JOIN pg_class t ON t.oid = c.conrelid
  JOIN unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord) ON true
  JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = k.attnum
  WHERE t.relname = 'like_comentarios' AND c.contype = 'p'
  GROUP BY c.conname;
  IF pk_name IS NOT NULL AND pk_cols <> 'id_like' THEN
    EXECUTE format('ALTER TABLE like_comentarios DROP CONSTRAINT %I', pk_name);
    ALTER TABLE like_comentarios ADD PRIMARY KEY (id_like);
  ELSIF pk_name IS NULL THEN
    ALTER TABLE like_comentarios ADD PRIMARY KEY (id_like);
  END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS uq_like_comentarios_personal
  ON like_comentarios(id_usuario, id_comentario) WHERE id_organizacion IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_like_comentarios_org
  ON like_comentarios(id_organizacion, id_comentario) WHERE id_organizacion IS NOT NULL;
