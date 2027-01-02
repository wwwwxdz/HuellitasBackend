package main

import (
	"context"
	"log"
	"path/filepath"

	"mascotas/internal/application/usecase"
	router_http "mascotas/internal/infrastructure/http"
	"mascotas/internal/infrastructure/http/handlers"
	"mascotas/internal/infrastructure/persistence"
	"mascotas/internal/infrastructure/service"
	"mascotas/internal/infrastructure/worker"
	"mascotas/internal/infrastructure/ws"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "mascotas/docs"
)

// @title           Huellitas API
// @version         1.0
// @description     API para la gestión de mascotas en el refugio Huellitas.
// @contact.name    Equipo Huellitas
// @contact.url     http://www.huellitas.com
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
	// Cargar variables de entorno
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	dsnOriginal := os.Getenv("DATABASE_URL")
	if dsnOriginal == "" {
		log.Fatal("DATABASE_URL variable not set")
	}
	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		log.Fatal("JWT_SECRET variable not set")
	}

	dsn := dsnOriginal
	// Supabase Pooler (Transaction mode) requires prepareThreshold=0.
	// We also add default_query_exec_mode=simple_protocol to fully disable prepared statements.
	if !strings.Contains(dsn, "prepareThreshold") {
		if strings.Contains(dsn, "?") {
			dsn += "&prepareThreshold=0"
		} else {
			dsn += "?prepareThreshold=0"
		}
	}
	if !strings.Contains(dsn, "default_query_exec_mode") {
		if strings.Contains(dsn, "?") {
			dsn += "&default_query_exec_mode=simple_protocol"
		} else {
			dsn += "?default_query_exec_mode=simple_protocol"
		}
	}

	// Conectar a la base de datos (Supabase)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:                              false,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Printf("Warning: Failed to connect with custom parameters: %v. Retrying with clean connection string...", err)
		db, err = gorm.Open(postgres.Open(dsnOriginal), &gorm.Config{
			PrepareStmt:                              false,
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err != nil {
			log.Fatal("Failed to connect to database after retry:", err)
		}
	}

	// Configurar pool de conexiones (clave para Supabase Transaction Pooler y evitar fugas/too many clients)
	if sqlDB, sqlErr := db.DB(); sqlErr == nil {
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
		sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	}

	// Habilitar extensiones espaciales y vectoriales
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS postgis").Error; err != nil {
		log.Printf("Warning: no se pudo habilitar la extensión postgis: %v", err)
	}
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		log.Printf("Warning: no se pudo habilitar la extensión vector: %v", err)
	}

	// Asegurar columnas de recompensa en la tabla antes de cargar SPs
	if err := db.Exec("ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS recompensa boolean DEFAULT false").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna recompensa: %v", err)
	}
	if err := db.Exec("ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS monto_recompensa numeric DEFAULT 0").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna monto_recompensa: %v", err)
	}
	if err := db.Exec("ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS total_vistas bigint DEFAULT 0").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna total_vistas: %v", err)
	}
	if err := db.Exec("ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS recordatorio_nivel integer NOT NULL DEFAULT 0").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna recordatorio_nivel: %v", err)
	}
	if err := db.Exec("ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS ultimo_recordatorio_en timestamp with time zone").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna ultimo_recordatorio_en: %v", err)
	}
	if err := db.Exec(`
		ALTER TABLE reporte_mascotas
			ADD COLUMN IF NOT EXISTS historia_reencuentro text DEFAULT '',
			ADD COLUMN IF NOT EXISTS foto_reencuentro text DEFAULT '',
			ADD COLUMN IF NOT EXISTS reunido_en timestamp with time zone,
			ADD COLUMN IF NOT EXISTS reunido_con_ayuda_app boolean NOT NULL DEFAULT false,
			ADD COLUMN IF NOT EXISTS id_usuario_ayudante uuid REFERENCES usuarios(id_usuario) ON DELETE SET NULL,
			ADD COLUMN IF NOT EXISTS id_avistamiento_clave uuid REFERENCES avistamientos(id_avistamiento) ON DELETE SET NULL;
		CREATE TABLE IF NOT EXISTS refresh_tokens (
			id_refresh_token uuid PRIMARY KEY DEFAULT gen_random_uuid(),
			id_usuario uuid NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			token_hash varchar(64) NOT NULL UNIQUE,
			expira_en timestamp with time zone NOT NULL,
			revocado boolean NOT NULL DEFAULT false,
			creado_en timestamp with time zone NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_refresh_tokens_usuario ON refresh_tokens(id_usuario) WHERE revocado = false;
	`).Error; err != nil {
		log.Printf("Warning: no se pudieron asegurar tablas/columnas de reencuentro y refresh_tokens: %v", err)
	}

	// Asegurar tabla reporte_vistas_diarias para agregación de métricas sin sobrecarga
	_ = db.Exec(`
		CREATE TABLE IF NOT EXISTS reporte_vistas_diarias (
			id_reporte_mascota UUID NOT NULL REFERENCES reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE,
			fecha DATE NOT NULL DEFAULT CURRENT_DATE,
			total_vistas BIGINT NOT NULL DEFAULT 1,
			PRIMARY KEY (id_reporte_mascota, fecha)
		);
		CREATE INDEX IF NOT EXISTS idx_reporte_vistas_diarias_fecha ON reporte_vistas_diarias(fecha);
	`).Error

	// Asegurar tablas de Organizaciones Aliadas (veterinarias, albergues, colectivos) y Eventos
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS organizaciones (
			id_organizacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_usuario_creador UUID NOT NULL REFERENCES usuarios(id_usuario),
			tipo VARCHAR(20) NOT NULL,
			nombre VARCHAR(150) NOT NULL,
			slug VARCHAR(160) NOT NULL UNIQUE,
			descripcion TEXT NOT NULL DEFAULT '',
			logo_url TEXT NOT NULL DEFAULT '',
			portada_url TEXT NOT NULL DEFAULT '',
			ruc VARCHAR(20) NOT NULL DEFAULT '',
			whatsapp VARCHAR(30) NOT NULL DEFAULT '',
			email_contacto VARCHAR(150) NOT NULL DEFAULT '',
			red_social_url TEXT NOT NULL DEFAULT '',
			actividades JSONB NOT NULL DEFAULT '[]'::jsonb,
			horarios JSONB NOT NULL DEFAULT '{}'::jsonb,
			departamento VARCHAR(100) NOT NULL DEFAULT '',
			provincia VARCHAR(100) NOT NULL DEFAULT '',
			distrito VARCHAR(100) NOT NULL DEFAULT '',
			ubicacion_texto VARCHAR(200) NOT NULL DEFAULT '',
			direccion VARCHAR(250) NOT NULL DEFAULT '',
			latitud NUMERIC,
			longitud NUMERIC,
			ubicacion GEOGRAPHY(Point, 4326),
			estado VARCHAR(20) NOT NULL DEFAULT 'pendiente',
			verificada BOOLEAN NOT NULL DEFAULT FALSE,
			motivo_rechazo TEXT NOT NULL DEFAULT '',
			revisado_por UUID REFERENCES usuarios(id_usuario) ON DELETE SET NULL,
			revisado_en TIMESTAMPTZ,
			creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			actualizado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			eliminado INT NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_organizaciones_estado ON organizaciones(estado) WHERE eliminado = 0;
		CREATE INDEX IF NOT EXISTS idx_organizaciones_creador ON organizaciones(id_usuario_creador) WHERE eliminado = 0;
		CREATE INDEX IF NOT EXISTS idx_organizaciones_ubicacion ON organizaciones USING GIST (ubicacion);

		CREATE TABLE IF NOT EXISTS organizacion_miembros (
			id_organizacion UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
			id_usuario UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			rol VARCHAR(20) NOT NULL DEFAULT 'editor',
			creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (id_organizacion, id_usuario)
		);
		CREATE INDEX IF NOT EXISTS idx_org_miembros_usuario ON organizacion_miembros(id_usuario);

		CREATE TABLE IF NOT EXISTS organizacion_invitaciones (
			id_invitacion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_organizacion UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
			id_usuario UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			invitado_por UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			rol VARCHAR(20) NOT NULL DEFAULT 'editor',
			estado VARCHAR(20) NOT NULL DEFAULT 'pendiente',
			creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			respondido_en TIMESTAMPTZ
		);
		CREATE UNIQUE INDEX IF NOT EXISTS ux_org_invitaciones_pendiente ON organizacion_invitaciones(id_organizacion, id_usuario) WHERE estado = 'pendiente';
		CREATE INDEX IF NOT EXISTS idx_org_invitaciones_usuario_pendiente ON organizacion_invitaciones(id_usuario, creado_en DESC) WHERE estado = 'pendiente';
		CREATE INDEX IF NOT EXISTS idx_org_invitaciones_org_pendiente ON organizacion_invitaciones(id_organizacion, creado_en DESC) WHERE estado = 'pendiente';

		CREATE TABLE IF NOT EXISTS eventos_organizacion (
			id_evento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_organizacion UUID NOT NULL REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
			id_usuario_autor UUID NOT NULL REFERENCES usuarios(id_usuario),
			tipo VARCHAR(30) NOT NULL,
			titulo VARCHAR(160) NOT NULL,
			descripcion TEXT NOT NULL DEFAULT '',
			imagen_url TEXT NOT NULL DEFAULT '',
			fecha_inicio TIMESTAMPTZ NOT NULL,
			fecha_fin TIMESTAMPTZ,
			es_gratuito BOOLEAN NOT NULL DEFAULT TRUE,
			costo_referencial NUMERIC NOT NULL DEFAULT 0,
			cupos_totales INT,
			url_inscripcion TEXT NOT NULL DEFAULT '',
			whatsapp_info VARCHAR(30) NOT NULL DEFAULT '',
			direccion VARCHAR(250) NOT NULL DEFAULT '',
			departamento VARCHAR(100) NOT NULL DEFAULT '',
			distrito VARCHAR(100) NOT NULL DEFAULT '',
			latitud NUMERIC,
			longitud NUMERIC,
			ubicacion GEOGRAPHY(Point, 4326),
			estado VARCHAR(20) NOT NULL DEFAULT 'publicado',
			creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			actualizado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			eliminado INT NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_eventos_org_fecha ON eventos_organizacion(fecha_inicio) WHERE estado = 'publicado' AND eliminado = 0;
		CREATE INDEX IF NOT EXISTS idx_eventos_org_org_fecha ON eventos_organizacion(id_organizacion, fecha_inicio) WHERE eliminado = 0;
		CREATE INDEX IF NOT EXISTS idx_eventos_org_geo ON eventos_organizacion USING GIST (ubicacion);
		ALTER TABLE eventos_organizacion ADD COLUMN IF NOT EXISTS editado_en TIMESTAMPTZ;

		CREATE TABLE IF NOT EXISTS historial_eventos_organizacion (
			id_historial_evento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_evento UUID NOT NULL REFERENCES eventos_organizacion(id_evento) ON DELETE CASCADE,
			id_usuario UUID NOT NULL REFERENCES usuarios(id_usuario),
			origen VARCHAR(20) NOT NULL DEFAULT 'organizacion',
			accion VARCHAR(20) NOT NULL,
			cambios JSONB NOT NULL DEFAULT '{}'::jsonb,
			creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_historial_eventos_evento ON historial_eventos_organizacion(id_evento, creado_en DESC);

		-- Soporte de actor organización (estilo Páginas) en comentarios y likes independientes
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

		ALTER TABLE reporte_mascotas
			ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_org
			ON reporte_mascotas(id_organizacion, creado_en DESC)
			WHERE id_organizacion IS NOT NULL AND eliminado = 0;

		-- Notificaciones separadas por organización (bandeja compartida del equipo)
		ALTER TABLE notificacions
			ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE;
		CREATE INDEX IF NOT EXISTS idx_notificacions_org_created
			ON notificacions(id_organizacion, creado_en DESC)
			WHERE id_organizacion IS NOT NULL AND esta_eliminado = false;
		CREATE INDEX IF NOT EXISTS idx_notificacions_org_unread
			ON notificacions(id_organizacion)
			WHERE id_organizacion IS NOT NULL AND leido = false AND esta_eliminado = false;
		CREATE INDEX IF NOT EXISTS idx_notificacions_user_personal
			ON notificacions(id_usuario, creado_en DESC)
			WHERE id_organizacion IS NULL AND esta_eliminado = false;

		-- Chats y mensajes independientes por organización (ciudadano <-> organización)
		ALTER TABLE chats
			ADD COLUMN IF NOT EXISTS id_organizacion UUID REFERENCES organizaciones(id_organizacion) ON DELETE CASCADE,
			ADD COLUMN IF NOT EXISTS oculto_por_org BOOLEAN NOT NULL DEFAULT false;
		CREATE UNIQUE INDEX IF NOT EXISTS uq_chats_usuario_org
			ON chats(id_usuario_uno, id_organizacion)
			WHERE id_organizacion IS NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_chats_org_visible
			ON chats(id_organizacion)
			WHERE id_organizacion IS NOT NULL AND oculto_por_org = false;

		ALTER TABLE mensajes
			ADD COLUMN IF NOT EXISTS id_organizacion_remitente UUID REFERENCES organizaciones(id_organizacion) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_mensajes_org_remitente
			ON mensajes(id_chat, id_organizacion_remitente)
			WHERE id_organizacion_remitente IS NOT NULL;
	`).Error; err != nil {
		log.Printf("Warning: no se pudieron asegurar las tablas de organizaciones: %v", err)
	}

	// Asegurar columna is_verificado en la tabla usuarios
	if err := db.Exec("ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS is_verificado boolean DEFAULT false").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna is_verificado: %v", err)
	}

	// Asegurar columna ultimo_cambio_nombre en la tabla usuarios
	if err := db.Exec("ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS ultimo_cambio_nombre timestamp").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna ultimo_cambio_nombre: %v", err)
	}

	// Asegurar columna foto_portada y preferencias_notificacion en la tabla usuarios
	if err := db.Exec("ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS foto_portada text DEFAULT ''").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna foto_portada: %v", err)
	}
	if err := db.Exec("ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS preferencias_notificacion jsonb NOT NULL DEFAULT '{}'::jsonb").Error; err != nil {
		log.Printf("Warning: no se pudo añadir la columna preferencias_notificacion: %v", err)
	}
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_usuarios_ubicacion_gist
		ON usuarios USING GIST (ubicacion)
		WHERE ubicacion IS NOT NULL AND radio IS NOT NULL AND radio > 0 AND esta_baneado = false;
	`).Error; err != nil {
		log.Printf("Warning: no se pudo asegurar el índice GIST de usuarios.ubicacion: %v", err)
	}

	// Asegurar tabla registro_usos para auditoría
	_ = db.Exec(`
		CREATE TABLE IF NOT EXISTS registro_usos (
			id_registro_uso UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_usuario UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			accion VARCHAR(100) NOT NULL,
			entidad_tipo VARCHAR(50),
			id_entidad UUID,
			ip VARCHAR(45),
			metadata JSONB DEFAULT '{}',
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)

	// Asegurar roles por defecto en la base de datos (evita error de FK usuarios_id_role_fkey)
	const defaultUserPerms = `[{"vista":"reportes","acciones":["leer","crear"]},{"vista":"comentarios","acciones":["leer","crear"]}]`
	if err := db.Exec(`
		INSERT INTO roles (id_role, nombre, slug, descripcion, permisos, color)
		VALUES 
			('a0000000-0000-0000-0000-000000000001', 'Administrador', 'admin', 'Acceso total al sistema', '[]'::jsonb, '#ef4444'),
			('b0000000-0000-0000-0000-000000000003', 'Moderador', 'moderator', 'Gestión de reportes y denuncias', '[]'::jsonb, '#f59e0b'),
			('c0000000-0000-0000-0000-000000000002', 'Usuario', 'user', 'Usuario estándar de la red', '` + defaultUserPerms + `'::jsonb, '#6366f1')
		ON CONFLICT (slug) DO NOTHING
	`).Error; err != nil {
		log.Printf("Warning: no se pudieron asegurar los roles por defecto: %v", err)
	}

	// Si el rol estándar 'user' existía sin permisos ('[]'), otorgar permisos básicos de comunidad
	_ = db.Exec(`
		UPDATE roles
		SET permisos = '` + defaultUserPerms + `'::jsonb
		WHERE slug = 'user' AND (permisos IS NULL OR permisos = '[]'::jsonb)
	`).Error

	// Asegurar que el rol 'user' siempre incluya el permiso base de comentarios (leer/crear) sin pisar otros permisos
	_ = db.Exec(`
		UPDATE roles
		SET permisos = COALESCE(permisos, '[]'::jsonb) || '[{"vista":"comentarios","acciones":["leer","crear"]}]'::jsonb
		WHERE slug = 'user'
		  AND NOT EXISTS (
		    SELECT 1 FROM jsonb_array_elements(COALESCE(permisos, '[]'::jsonb)) elem
		    WHERE elem->>'vista' = 'comentarios'
		  )
	`).Error

	// Asegurar tabla de configuración del sistema (flags globales como autopublicación en Facebook)
	_ = db.Exec(`
		CREATE TABLE IF NOT EXISTS configuracion_sistema (
			clave TEXT PRIMARY KEY,
			valor_bool BOOLEAN NOT NULL DEFAULT false,
			actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`).Error
	_ = db.Exec(`
		INSERT INTO configuracion_sistema (clave, valor_bool)
		VALUES ('facebook_auto_publish', false)
		ON CONFLICT (clave) DO NOTHING
	`).Error

	// Asegurar especies por defecto (Solo Perro, Gato y Otro)
	_ = db.Exec("ALTER TABLE especies ADD COLUMN IF NOT EXISTS icono_url text DEFAULT ''").Error
	_ = db.Exec(`
		INSERT INTO especies (id_especie, nombre)
		VALUES 
			('ec683f4e-9c75-4092-8822-43fb44b907e7', 'Perro'),
			('5b267400-c618-47d6-9d59-63e5666b7602', 'Gato'),
			('10000000-0000-0000-0000-000000000006', 'Otro')
		ON CONFLICT (nombre) DO UPDATE SET nombre = EXCLUDED.nombre;
	`).Error

	// Asegurar razas por defecto (Perro y Gato)
	_ = db.Exec(`
		INSERT INTO razas (id_raza, id_especie, nombre)
		VALUES 
			('10000000-0000-0000-0000-000000000101', 'ec683f4e-9c75-4092-8822-43fb44b907e7', 'Mestizo / Criollo'),
			('10000000-0000-0000-0000-000000000102', 'ec683f4e-9c75-4092-8822-43fb44b907e7', 'Pitbull Terrier'),
			('10000000-0000-0000-0000-000000000103', 'ec683f4e-9c75-4092-8822-43fb44b907e7', 'Golden Retriever'),
			('10000000-0000-0000-0000-000000000104', 'ec683f4e-9c75-4092-8822-43fb44b907e7', 'Schnauzer'),
			('10000000-0000-0000-0000-000000000105', '5b267400-c618-47d6-9d59-63e5666b7602', 'Siamés'),
			('10000000-0000-0000-0000-000000000106', '5b267400-c618-47d6-9d59-63e5666b7602', 'Persa'),
			('10000000-0000-0000-0000-000000000107', '5b267400-c618-47d6-9d59-63e5666b7602', 'Mestizo / Común')
		ON CONFLICT (id_raza) DO NOTHING;
	`).Error

	// Asegurar tablas de avistamientos
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS avistamientos (
			id_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_reporte_mascota UUID NOT NULL,
			id_usuario_informante UUID NOT NULL,
			latitud NUMERIC,
			longitud NUMERIC,
			radio NUMERIC,
			fecha_avistamiento TEXT,
			hora_avistamiento TEXT,
			ubicacion TEXT,
			descripcion TEXT,
			estado INT DEFAULT 2, -- 1=aceptado, 2=pendiente, 3=rechazado
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			actualizado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`).Error; err != nil {
		log.Printf("Warning: no se pudo crear la tabla avistamientos: %v", err)
	}

	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS imagen_avistamientos (
			id_imagen_avistamiento UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_avistamiento UUID NOT NULL,
			url TEXT NOT NULL,
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`).Error; err != nil {
		log.Printf("Warning: no se pudo crear la tabla imagen_avistamientos: %v", err)
	}

	// Asegurar tablas de maestros para tamaño y pelaje (utilizados para comparaciones y quizz)
	_ = db.Exec(`
		CREATE TABLE IF NOT EXISTS tamanios (
			id_tamanio UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			nombre VARCHAR(100) NOT NULL UNIQUE,
			slug VARCHAR(50) NOT NULL UNIQUE,
			descripcion TEXT,
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			actualizado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS pelajes (
			id_pelaje UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			nombre VARCHAR(100) NOT NULL UNIQUE,
			slug VARCHAR(50) NOT NULL UNIQUE,
			descripcion TEXT,
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			actualizado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS id_tamanio UUID REFERENCES tamanios(id_tamanio) ON DELETE SET NULL;
		ALTER TABLE reporte_mascotas ADD COLUMN IF NOT EXISTS id_pelaje UUID REFERENCES pelajes(id_pelaje) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_id_tamanio ON reporte_mascotas(id_tamanio);
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_id_pelaje ON reporte_mascotas(id_pelaje);

		-- Eliminar columnas obsoletas de tamaño y pelaje de la tabla reporte_mascotas
		ALTER TABLE reporte_mascotas DROP COLUMN IF EXISTS tamanio;
		ALTER TABLE reporte_mascotas DROP COLUMN IF EXISTS pelo;
		ALTER TABLE reporte_mascotas DROP COLUMN IF EXISTS pelaje;

		INSERT INTO tamanios (id_tamanio, nombre, slug, descripcion)
		VALUES 
			('20000000-0000-0000-0000-000000000001', 'Mini / Toy', 'toy', 'Muy pequeño, hasta 4 kg'),
			('20000000-0000-0000-0000-000000000002', 'Pequeño', 'pequeno', 'Aproximadamente de 5 a 10 kg'),
			('20000000-0000-0000-0000-000000000003', 'Mediano', 'mediano', 'Aproximadamente de 11 a 25 kg'),
			('20000000-0000-0000-0000-000000000004', 'Grande', 'grande', 'Aproximadamente de 26 a 44 kg'),
			('20000000-0000-0000-0000-000000000005', 'Gigante', 'gigante', 'Más de 45 kg')
		ON CONFLICT (slug) DO NOTHING;

		INSERT INTO pelajes (id_pelaje, nombre, slug, descripcion)
		VALUES 
			('30000000-0000-0000-0000-000000000001', 'Sin pelo', 'sin_pelo', 'Sin pelaje o calvo'),
			('30000000-0000-0000-0000-000000000002', 'Corto', 'corto', 'Pelo pegado al cuerpo'),
			('30000000-0000-0000-0000-000000000003', 'Semilargo', 'semilargo', 'Largo intermedio con volumen'),
			('30000000-0000-0000-0000-000000000004', 'Largo', 'largo', 'Pelo largo y fluido'),
			('30000000-0000-0000-0000-000000000005', 'Duro / Alambre', 'duro', 'Textura rígida o áspera'),
			('30000000-0000-0000-0000-000000000006', 'Rizado', 'rizado', 'Ondulado o en bucles')
		ON CONFLICT (slug) DO NOTHING;
	`).Error

	_ = db.Exec("ALTER TABLE avistamientos ADD CONSTRAINT fk_avistamientos_reporte FOREIGN KEY (id_reporte_mascota) REFERENCES reporte_mascotas(id_reporte_mascota) ON DELETE CASCADE").Error
	_ = db.Exec("ALTER TABLE avistamientos ADD CONSTRAINT fk_avistamientos_usuario FOREIGN KEY (id_usuario_informante) REFERENCES usuarios(id_usuario) ON DELETE CASCADE").Error
	_ = db.Exec("ALTER TABLE imagen_avistamientos ADD CONSTRAINT fk_imagen_avistamientos_avistamiento FOREIGN KEY (id_avistamiento) REFERENCES avistamientos(id_avistamiento) ON DELETE CASCADE").Error

	// Asegurar tabla colecciones y columna id_coleccion en guardado_reportes
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS colecciones (
			id_coleccion UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			id_usuario UUID NOT NULL REFERENCES usuarios(id_usuario) ON DELETE CASCADE,
			nombre VARCHAR(100) NOT NULL,
			descripcion TEXT,
			es_privada BOOLEAN NOT NULL DEFAULT true,
			creado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			actualizado_en TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			CONSTRAINT colecciones_usuario_nombre_unique UNIQUE(id_usuario, nombre)
		);
		CREATE INDEX IF NOT EXISTS idx_colecciones_id_usuario ON colecciones(id_usuario);
		ALTER TABLE guardado_reportes ADD COLUMN IF NOT EXISTS id_coleccion UUID REFERENCES colecciones(id_coleccion) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_guardado_reportes_id_usuario ON guardado_reportes(id_usuario);
		CREATE INDEX IF NOT EXISTS idx_guardado_reportes_id_coleccion ON guardado_reportes(id_coleccion);
	`).Error; err != nil {
		log.Printf("Warning: no se pudo asegurar el esquema de colecciones/guardado_reportes: %v", err)
	}

	// Asegurar columna embedding flexible (soporta 768d y 384d) e índices HNSW parciales por modelo
	if err := db.Exec(`
		DROP INDEX IF EXISTS idx_imagen_mascota_embedding_hnsw;
		DO $$
		BEGIN
			IF EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'imagen_mascota' AND column_name = 'embedding'
			) THEN
				BEGIN
					ALTER TABLE imagen_mascota ALTER COLUMN embedding TYPE vector;
				EXCEPTION WHEN OTHERS THEN
					RAISE NOTICE 'No se pudo ajustar embedding a vector: %', SQLERRM;
				END;
			END IF;
		END $$;
		CREATE INDEX IF NOT EXISTS idx_imagen_mascota_embedding_hnsw_768
			ON imagen_mascota USING hnsw ((embedding::vector(768)) vector_cosine_ops)
			WHERE embedding IS NOT NULL AND embedding_modelo = 'dinov2-base-fp32-onnx';
		CREATE INDEX IF NOT EXISTS idx_imagen_mascota_embedding_hnsw_384
			ON imagen_mascota USING hnsw ((embedding::vector(384)) vector_cosine_ops)
			WHERE embedding IS NOT NULL AND embedding_modelo = 'dinov2-small-fp32-onnx';
		CREATE INDEX IF NOT EXISTS idx_imagen_mascota_embedding_modelo
			ON imagen_mascota (embedding_modelo);
	`).Error; err != nil {
		log.Printf("Warning: no se pudo asegurar los índices HNSW de imagen_mascota: %v", err)
	}

	// Asegurar índices de likes y notificaciones para lecturas O(1) / indexadas
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_like_reportes_id_reporte ON like_reportes(id_reporte_mascota);
		CREATE INDEX IF NOT EXISTS idx_like_reportes_usuario_creado ON like_reportes(id_usuario, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_like_comentarios_id_comentario ON like_comentarios(id_comentario);
		CREATE INDEX IF NOT EXISTS idx_notificacions_dedup_like ON notificacions(id_usuario, id_actor, id_entidad, creado_en DESC) WHERE tipo = 'LIKE';
		CREATE INDEX IF NOT EXISTS idx_notificacions_usuario_feed ON notificacions(id_usuario, creado_en DESC) WHERE esta_eliminado = false;
		CREATE INDEX IF NOT EXISTS idx_notificacions_usuario_unread ON notificacions(id_usuario) WHERE leido = false AND esta_eliminado = false;
		CREATE INDEX IF NOT EXISTS idx_comentario_reportes_raices ON comentario_reportes(id_reporte_mascota, creado_en DESC) WHERE esta_eliminado = false AND id_comentario_padre IS NULL;
		CREATE INDEX IF NOT EXISTS idx_comentario_reportes_padre ON comentario_reportes(id_comentario_padre, creado_en ASC) WHERE esta_eliminado = false;
		CREATE INDEX IF NOT EXISTS idx_mensajes_chat_creado ON mensajes(id_chat, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_mensajes_no_leidos ON mensajes(id_chat, id_remitente) WHERE leido = false;
		CREATE INDEX IF NOT EXISTS idx_chats_usuario_uno ON chats(id_usuario_uno);
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_ubicacion_texto ON reporte_mascotas(departamento, provincia, distrito) WHERE eliminado = 0 AND esta_archivado = false;
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_recordatorio ON reporte_mascotas(estado, recordatorio_nivel, creado_en) WHERE eliminado = 0 AND esta_archivado = false AND estado IN (1, 2, 3);
		CREATE INDEX IF NOT EXISTS idx_chats_usuario_dos ON chats(id_usuario_dos);
		CREATE INDEX IF NOT EXISTS idx_usuario_bloqueados_par ON usuario_bloqueados(id_usuario_que_bloquea, id_usuario_que_es_bloqueado);
		CREATE INDEX IF NOT EXISTS idx_compartido_reportes_usuario_creado ON compartido_reportes(id_usuario, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_compartido_reportes_reporte ON compartido_reportes(id_reporte_mascota);
		CREATE INDEX IF NOT EXISTS idx_guardado_reportes_coleccion_creado ON guardado_reportes(id_coleccion, creado_en DESC) WHERE id_coleccion IS NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_imagen_mascota_reporte_principal ON imagen_mascota(id_reporte_mascota, es_principal DESC, creado_en ASC);
		CREATE INDEX IF NOT EXISTS idx_avistamientos_reporte_creado ON avistamientos(id_reporte_mascota, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_denuncia_estado_creado ON denuncia(estado, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_denuncia_objetivo ON denuncia(tipo_objetivo, id_objetivo);
		CREATE INDEX IF NOT EXISTS idx_registro_moderacions_objetivo ON registro_moderacions(tipo_objetivo, id_objetivo, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_registro_usos_usuario_creado ON registro_usos(id_usuario, creado_en DESC);
		CREATE INDEX IF NOT EXISTS idx_reporte_mascotas_ubicacion_gist ON reporte_mascotas USING GIST (ubicacion) WHERE eliminado = 0 AND esta_archivado = false;
	`).Error; err != nil {
		log.Printf("Warning: no se pudieron asegurar los índices de likes/notificaciones: %v", err)
	}

	// Sincronizar total_comentarios en reportes antiguos para lectura O(1) exacta en feed y compartidos
	_ = db.Exec(`
		UPDATE reporte_mascotas rm
		SET total_comentarios = sub.cnt
		FROM (
			SELECT rm2.id_reporte_mascota, COUNT(cr.id_comentario)::INT AS cnt
			FROM reporte_mascotas rm2
			LEFT JOIN comentario_reportes cr
				ON cr.id_reporte_mascota = rm2.id_reporte_mascota
			   AND cr.esta_eliminado = false
			WHERE rm2.eliminado = 0
			GROUP BY rm2.id_reporte_mascota
		) sub
		WHERE rm.id_reporte_mascota = sub.id_reporte_mascota
		  AND COALESCE(rm.total_comentarios, -1) <> sub.cnt
	`).Error

	// Ejecutar scripts SQL de funciones/stored procedures de la carpeta SP
	sqlFiles, err := filepath.Glob("SP/*.sql")
	if err != nil {
		log.Printf("Warning: error al buscar archivos SQL en SP/: %v", err)
	} else {
		for _, file := range sqlFiles {
			content, err := os.ReadFile(file)
			if err != nil {
				log.Printf("Warning: no se pudo leer el archivo %s: %v", file, err)
				continue
			}
			if err := db.Exec(string(content)).Error; err != nil {
				log.Printf("Warning: error al ejecutar el script %s: %v", file, err)
			} else {
				log.Printf("Stored Procedure/Función cargada con éxito: %s", file)
			}
		}
	}

	// Inicializar dependencias (Inyección de dependencias)
	especieRepo := persistence.NewPostgresEspecieRepository(db)
	especieUC := usecase.NewEspecieUseCase(especieRepo)
	especieHandler := handlers.NewEspecieHandler(especieUC)

	razaRepo := persistence.NewPostgresRazaRepository(db)
	razaUC := usecase.NewRazaUseCase(razaRepo)
	razaHandler := handlers.NewRazaHandler(razaUC)

	colorRepo := persistence.NewPostgresColorRepository(db)
	colorUC := usecase.NewColorUseCase(colorRepo)
	colorHandler := handlers.NewColorHandler(colorUC)

	tamanioRepo := persistence.NewPostgresTamanioRepository(db)
	tamanioUC := usecase.NewTamanioUseCase(tamanioRepo)
	tamanioHandler := handlers.NewTamanioHandler(tamanioUC)

	pelajeRepo := persistence.NewPostgresPelajeRepository(db)
	pelajeUC := usecase.NewPelajeUseCase(pelajeRepo)
	pelajeHandler := handlers.NewPelajeHandler(pelajeUC)

	reporteRepo := persistence.NewPostgresReporteMascotaRepository(db)
	historialRepo := persistence.NewPostgresHistorialRepository(db)
	compartirRepo := persistence.NewPostgresCompartirRepository(db)

	roleRepo := persistence.NewPostgresRoleRepository(db)
	roleUC := usecase.NewRoleUseCase(roleRepo)
	roleHandler := handlers.NewRoleHandler(roleUC)

	usuarioRepo := persistence.NewPostgresUsuarioRepository(db)
	codigoRegistroRepo := persistence.NewPostgresCodigoRegistroRepository(db)
	emailService := service.NewEmailService()
	cloudinaryService := service.NewCloudinaryService()
	usuarioUC := usecase.NewUsuarioUseCase(usuarioRepo, roleRepo, codigoRegistroRepo, emailService, cloudinaryService)
	usuarioHandler := handlers.NewUsuarioHandler(usuarioUC)

	refreshTokenRepo := persistence.NewPostgresRefreshTokenRepository(db)
	authUC := usecase.NewAuthUseCase(usuarioRepo, refreshTokenRepo)
	authHandler := handlers.NewAuthHandler(authUC)

	// Notificaciones (singleton hub)
	notifHub := ws.GetNotificationHub()
	notifHub.SetRepository(usuarioRepo)

	// FCM Push Service (Firebase Cloud Messaging)
	fcmService := service.NewFCMService("firebase-service-account.json")
	
	// Chat Hub (singleton)
	chatHub := ws.GetChatHub()
	chatHub.SetRepository(usuarioRepo)
	notifRepo := persistence.NewPostgresNotificacionRepository(db)
	notifUC := usecase.NewNotificacionUseCase(notifRepo, usuarioRepo, fcmService, notifHub)
	notifHandler := handlers.NewNotificacionHandler(notifUC, notifHub)

	moderacionRepo := persistence.NewPostgresModeracionRepository(db)

	comentarioRepo := persistence.NewPostgresComentarioRepository(db)
	comentarioUC := usecase.NewComentarioUseCase(comentarioRepo, notifUC, reporteRepo, usuarioRepo, moderacionRepo)
	comentarioHandler := handlers.NewComentarioHandler(comentarioUC)

	iaService := service.NewIAService()
	iaRepo := persistence.NewPostgresIARepository(db)
	iaUC := usecase.NewIAUseCase(iaRepo, usuarioRepo, iaService)
	iaHandler := handlers.NewIAHandler(iaUC)

	fbPublisher := service.NewFacebookService(db)
	systemConfigHandler := handlers.NewSystemConfigHandler(fbPublisher, usuarioRepo)
	reporteUC := usecase.NewReporteMascotaUseCase(reporteRepo, historialRepo, usuarioRepo, notifUC, compartirRepo, fbPublisher, iaUC, cloudinaryService, moderacionRepo)
	reporteHandler := handlers.NewReporteMascotaHandler(reporteUC)

	likeRepo := persistence.NewPostgresLikeRepository(db)
	likeUC := usecase.NewLikeUseCase(likeRepo, notifUC, reporteRepo)
	likeHandler := handlers.NewLikeHandler(likeUC)

	likeComentarioRepo := persistence.NewPostgresLikeComentarioRepository(db)
	likeComentarioUC := usecase.NewLikeComentarioUseCase(likeComentarioRepo, notifUC, comentarioRepo)
	likeComentarioHandler := handlers.NewLikeComentarioHandler(likeComentarioUC)

	solicitudDesbaneoRepo := persistence.NewPostgresSolicitudDesbaneoRepository(db)
	solicitudDesbaneoUC := usecase.NewSolicitudDesbaneoUseCase(solicitudDesbaneoRepo, usuarioRepo, moderacionRepo)
	solicitudDesbaneoHandler := handlers.NewSolicitudDesbaneoHandler(solicitudDesbaneoUC)

	amistadRepo := persistence.NewPostgresAmistadRepository(db)
	amistadUC := usecase.NewAmistadUseCase(amistadRepo, usuarioRepo)
	amistadHandler := handlers.NewAmistadHandler(amistadUC)

	organizacionRepo := persistence.NewPostgresOrganizacionRepository(db)

	chatRepo := persistence.NewPostgresChatRepository(db)
	chatUC := usecase.NewChatUseCase(chatRepo, usuarioRepo, organizacionRepo, notifUC)
	chatHandler := handlers.NewChatHandler(chatUC, usuarioRepo)

	avistamientoRepo := persistence.NewPostgresAvistamientoRepository(db)
	avistamientoUC := usecase.NewAvistamientoUseCase(avistamientoRepo, reporteRepo, chatRepo, usuarioRepo, notifUC)
	avistamientoHandler := handlers.NewAvistamientoHandler(avistamientoUC)

	moderacionUC := usecase.NewModeracionUseCase(moderacionRepo, usuarioRepo, comentarioRepo, reporteRepo)
	moderacionHandler := handlers.NewModeracionHandler(moderacionUC)

	denunciaRepo := persistence.NewPostgresDenunciaRepository(db)
	denunciaUC := usecase.NewDenunciaUseCase(denunciaRepo, usuarioRepo, reporteRepo, comentarioRepo, chatRepo, notifUC, moderacionRepo)
	denunciaHandler := handlers.NewDenunciaHandler(denunciaUC)

	geoProvider := service.NewNominatimService("HuellitasApp/1.0 (contacto: admin@huellitas.com)")
	ipGeoProvider := service.NewIPGeoService()
	locationUC := usecase.NewLocationUseCase(geoProvider, ipGeoProvider)
	locationHandler := handlers.NewLocationHandler(locationUC)

	coleccionRepo := persistence.NewPostgresColeccionRepository(db)
	guardadoRepo := persistence.NewPostgresGuardadoReporteRepository(db)
	coleccionUC := usecase.NewColeccionUseCase(coleccionRepo, guardadoRepo, reporteRepo)
	coleccionHandler := handlers.NewColeccionHandler(coleccionUC)

	organizacionUC := usecase.NewOrganizacionUseCase(organizacionRepo, usuarioRepo, notifUC)
	organizacionHandler := handlers.NewOrganizacionHandler(organizacionUC)

	eventoRepo := persistence.NewPostgresEventoRepository(db)
	eventoUC := usecase.NewEventoUseCase(eventoRepo, organizacionRepo, usuarioRepo)
	eventoHandler := handlers.NewEventoHandler(eventoUC)

	uploadHandler := handlers.NewUploadHandler(cloudinaryService)

	var sqlDBPinger handlers.DBPinger
	if sqlDB, err := db.DB(); err == nil {
		sqlDBPinger = sqlDB
	}
	healthHandler := handlers.NewHealthHandler(sqlDBPinger, iaService)

	// Worker periódico de recordatorios para reportes abiertos (15 y 30 días)
	recordatorioWorker := worker.NewReporteRecordatorioWorker(reporteRepo, notifUC, emailService)
	go recordatorioWorker.Start(context.Background())

	// Iniciar servidor HTTP
	r := router_http.NewRouter(reporteHandler, usuarioHandler, authHandler, comentarioHandler, likeHandler, likeComentarioHandler, solicitudDesbaneoHandler, amistadHandler, chatHandler, moderacionHandler, denunciaHandler, notifHandler, roleHandler, especieHandler, razaHandler, colorHandler, tamanioHandler, pelajeHandler, locationHandler, avistamientoHandler, coleccionHandler, organizacionHandler, eventoHandler, iaHandler, systemConfigHandler, uploadHandler, healthHandler, usuarioRepo, organizacionRepo)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Recarga automática de Stored Procedures
	log.Printf("Server running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}
