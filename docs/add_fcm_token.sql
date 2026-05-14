-- Añadir columna fcm_token a la tabla usuarios si no existe
DO $$ 
BEGIN 
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='usuarios' AND column_name='fcm_token') THEN
        ALTER TABLE usuarios ADD COLUMN fcm_token TEXT;
    END IF;
END $$;
