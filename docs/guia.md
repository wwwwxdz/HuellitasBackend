# Guía Completa de Arquitectura, Tecnologías y Conexiones — Huellitas al Rescate

> **Última auditoría:** basada en el estado real del código fuente en `Huellitas/` (Backend Go), `PA/`, `HW/`, `HuellitasWeb/` y `HuellitasMobil/`.

---

## 1. Visión General del Ecosistema y Cómo se Conecta Todo

El proyecto **Huellitas al Rescate** está compuesto por **1 backend central en Go**, **1 base de datos PostgreSQL (Supabase self-hosted)** y **4 proyectos cliente** (3 web y 1 móvil), apoyados en servicios externos para imágenes, correos, notificaciones push y geocodificación.

```mermaid
flowchart LR
    subgraph Clientes["Clientes"]
        PA["PA (Panel Admin)<br/>Angular 21 + SSR"]
        HW["HW (Web)<br/>Angular 21"]
        NEXT["HuellitasWeb<br/>Next.js 16 + React 19"]
        MOB["HuellitasMobil<br/>Flutter / Dart 3"]
    end

    subgraph Backend["Backend (Huellitas/)"]
        API["API REST (Gin)<br/>/api/v1/*"]
        WS_N["NotificationHub (WS)<br/>/api/v1/notificaciones/ws"]
        WS_C["ChatHub (WS)<br/>/api/v1/chats/:id/ws"]
        SWAG["Swagger UI<br/>/swagger/index.html"]
    end

    subgraph DB["Base de Datos (Dokploy)"]
        PG["PostgreSQL 17 (Supabase)<br/>PostGIS + pgvector + 30 SPs"]
    end

    subgraph Externos["Servicios Externos"]
        CLD["Cloudinary<br/>(Almacenamiento de imágenes)"]
        RES["Resend<br/>(Emails de verificación y recuperación)"]
        FCM["Firebase Cloud Messaging<br/>(Push notifications móviles)"]
        NOM["Nominatim / OpenStreetMap<br/>(Geocodificación inversa)"]
    end

    PA & HW & NEXT & MOB -->|"HTTPS + JWT (Bearer)"| API
    PA & MOB -->|"WebSocket (?token=JWT)"| WS_N
    PA & MOB -->|"WebSocket (?token=JWT)"| WS_C
    PA & MOB -->|"Subida directa de imágenes"| CLD
    API -->|"GORM + pgx + SPs SQL"| PG
    API -->|"REST (SDK resend-go)"| RES
    API -->|"SDK firebase-admin"| FCM
    API -->|"HTTP GET /reverse"| NOM
    FCM -.->|"Push a dispositivos"| MOB
```

### Flujo de imágenes (dato clave)
El backend en Go **no procesa ni sube archivos binarios a Cloudinary** (no hay referencias a `CLOUDINARY_URL` en el código Go). Los clientes suben las fotos directamente a Cloudinary usando su `cloudName` y `uploadPreset`, y luego envían únicamente las **URLs resultantes** en los JSON de la API.

---

## 2. Tecnologías Utilizadas

### A. Backend (`Huellitas/`)
| Tecnología / Librería | Versión (`go.mod`) | Propósito |
|---|---|---|
| **Go** | `1.25.6` (`Dockerfile` usa `golang:1.26-alpine`) | Lenguaje principal del servidor |
| **Gin** (`github.com/gin-gonic/gin`) | `v1.12.0` | Framework HTTP / REST |
| **gin-contrib/cors** | `v1.7.7` | Middleware dinámico de CORS |
| **GORM + driver Postgres** (`pgx/v5`) | `v1.31.1` / `v1.6.0` | ORM y conexión a PostgreSQL |
| **PostgreSQL (Supabase)** | `17.6` | BD relacional con **PostGIS** (geoespacial) y **pgvector** (embeddings IA) |
| **JWT** (`golang-jwt/jwt/v5`) | `v5.3.1` | Autenticación stateless |
| **bcrypt** (`golang.org/x/crypto`) | `v0.51.0` | Hashing de contraseñas |
| **Gorilla WebSocket** | `v1.5.3` | Chat y notificaciones/presencia en tiempo real |
| **Resend** (`resend-go/v3`) | `v3.6.0` | Envío de códigos de registro y recuperación por correo (con modo simulación en consola si no hay `RESEND_API_KEY`) |
| **Firebase Admin SDK** (`firebase.google.com/go/v4`) | `v4.20.0` | Notificaciones Push (FCM) usando `firebase-service-account.json` |
| **Nominatim (OpenStreetMap)** | API HTTP | Geocodificación inversa (`GET /api/v1/location/reverse`) |
| **Swaggo** (`swag` / `gin-swagger`) | `v1.16.6` / `v1.6.1` | Documentación OpenAPI / Swagger UI |
| **godotenv** | `v1.5.1` | Carga de variables desde `.env` en local |

### B. Clientes (Frontends y App Móvil)
| Proyecto | Stack Principal | Notas Clave |
|---|---|---|
| **`PA/`** (Panel Admin) | Angular 21, Angular SSR (Express 5), Signals, Leaflet, `ubigeo-peru`, `ngx-skeleton-loader`, Vitest | Desplegado en Netlify (`pahuellitas.netlify.app`). Usa `ConfigService` + interceptors dinámicos (`urlInterceptor`, `authInterceptor`) y WebSockets. |
| **`HW/`** (Huellitas Web) | Angular 21, Leaflet, `ubigeo-peru` | Versión web en Angular (sin SSR). |
| **`HuellitasWeb/`** | Next.js 16.2.6, React 19.2.4, TypeScript 5, Sass, Leaflet | Versión web en Next.js / React. |
| **`HuellitasMobil/`** | Flutter (Dart `^3.11.5`), `dio`, `signals_flutter`, `web_socket_channel`, `flutter_map`, `geolocator`, `cloudinary_public`, `firebase_messaging`, `awesome_notifications`, `home_widget`, `quick_actions` | App móvil con soporte de push FCM, notificaciones locales, mapas, widgets de inicio y subida directa a Cloudinary. |

---

## 3. Arquitectura Interna del Backend (Clean Architecture)

El backend en `Huellitas/` está organizado en capas:

```text
Huellitas/
├── cmd/api/main.go                 # Punto de entrada: DB, extensiones, DDLs rápidos, SPs, DI y arranque HTTP
├── SP/                             # 9 archivos SQL con 30 Stored Procedures / funciones PostgreSQL
├── docs/                           # Documentación, swagger.json/yaml, schemas y migraciones SQL
├── firebase-service-account.json   # Credenciales de Firebase Admin (FCM)
├── Dockerfile                      # Build multi-stage (golang:1.26-alpine -> alpine:latest)
└── internal/
    ├── domain/
    │   ├── entity/                 # 34 archivos (entidades GORM + value objects: Spatial, Permiso, Restriccion)
    │   └── repository/             # Interfaces de repositorios
    ├── application/
    │   └── usecase/                # Lógica de negocio (inyección de dependencias)
    └── infrastructure/
        ├── http/
        │   ├── router.go           # Definición de rutas /api/v1, CORS y Swagger
        │   ├── handlers/           # Controladores HTTP / WS
        │   └── middleware/         # JWTAuth, JWTOptional, CheckRestricciones, RequierePermiso
        ├── persistence/            # Implementaciones PostgreSQL (GORM + llamadas a SPs)
        ├── service/                # email_service (Resend), fcm_service (Firebase), geocoding_service (Nominatim)
        └── ws/                     # notification_hub.go y chat_hub.go (singletons)
```

### ¿Qué ocurre al arrancar `cmd/api/main.go`?
1. Carga `.env` con `godotenv` (si no existe, usa variables del sistema como en Dokploy).
2. Se conecta a `DATABASE_URL` con `prepareThreshold=0` y `default_query_exec_mode=simple_protocol` (pensado para Supabase Pooler). Si falla con esos parámetros, reintenta con el DSN limpio.
3. Habilita extensiones `postgis` y `vector`.
4. Ejecuta parches DDL idempotentes (`ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, `CREATE TABLE IF NOT EXISTS` para `reporte_vistas_diarias`, `registro_usos`, `avistamientos`, `imagen_avistamientos`, `tamanios`, `pelajes`) y seeds mínimos (`roles`, `especies`, `razas`, `tamanios`, `pelajes`).
5. Lee y ejecuta todos los archivos `SP/*.sql` en PostgreSQL (**ver advertencia de Dockerfile en la Sección 6**).
6. El bloque `db.AutoMigrate(...)` está **comentado** actualmente (solo se mantiene preparado para creación inicial de un VPS vacío).
7. Instancia repositorios → casos de uso → servicios (`EmailService`, `FCMService`, `NominatimService`) → hubs WS (`NotificationHub`, `ChatHub`) → handlers → router Gin.
8. Levanta el servidor HTTP en `:PORT` (default `8080`, en `.env` / Dokploy `8081`).

---

## 4. Autenticación, Sesión, Permisos y Tiempo Real

### A. Login, Logout y Recuperación
- **Registro con verificación por email:** `POST /api/v1/auth/request-register-code` → `POST /api/v1/auth/register-with-code` (y registro directo `POST /api/v1/usuarios`).
- **Recuperación de contraseña:** `POST /api/v1/auth/request-code` → `POST /api/v1/auth/reset-password`.
- **Login:** `POST /api/v1/auth/login` valida contraseña con `bcrypt`, genera JWT firmado con `JWT_SECRET`, actualiza `ultimo_login` y registra ping inicial (`UpdateUltimoPing`) marcando al usuario como **online**.
  - *Nota:* Se permite login a usuarios baneados para que obtengan un JWT y puedan apelar en `/solicitudes-desbaneo`.
- **Logout:** `POST /api/v1/auth/logout` ejecuta `ClearUltimoPing` (`ultimo_ping = NULL`), marcando al usuario como **offline**.
- **Perfil actual:** `GET /api/v1/auth/me`.

### B. Middlewares de Seguridad (`internal/infrastructure/http/middleware/`)
- `JWTAuth`: Exige token válido (en header `Authorization: Bearer ...` o query param `?token=...` para WebSockets).
- `JWTOptional`: Permite acceso público pero identifica al usuario si envía token (ej. feed, comentarios, likes, mapa).
- `CheckRestricciones`: Bloquea acciones si el usuario tiene restricciones temporales activas (`publicacion`, `comentario`, `chat`).
- `RequierePermiso` / `RequiereAlMenosUnPermiso`: Valida permisos granulares del rol o del usuario (`vista`, `accion`). Los roles `admin` tienen bypass.

### C. Presencia Online / Offline y WebSockets
Un usuario se considera **Online** si `Activo` es explícito o si `ultimo_ping` ocurrió hace **menos de 90 segundos**.

El backend mantiene **2 hubs WebSocket singleton**:
1. **`NotificationHub`** (`GET /api/v1/notificaciones/ws`):
   - `Register` → `UpdateUltimoPing` (Online inmediato).
   - `WritePump` → envía `PingMessage` nativo cada **30s**.
   - `ReadPump` → al recibir `Pong` o cualquier mensaje del cliente, renueva `ultimo_ping`.
   - `Unregister` → si era la última conexión abierta del usuario, ejecuta `ClearUltimoPing` (Offline inmediato).
2. **`ChatHub`** (`GET /api/v1/chats/:id/ws`):
   - Gestiona mensajes en tiempo real (`mensaje`, `leido`, `error`, `ping`) por sala de chat y también renueva `ultimo_ping` en registro, pong y mensajes entrantes.

El endpoint HTTP `POST /api/v1/auth/heartbeat` sigue existiendo como **fallback** para clientes que no tengan WebSocket abierto.

### D. Notificaciones Push (FCM)
El caso de uso `NotificacionUseCase` combina ambos canales: guarda en BD (`notificacions`), envía en vivo por `NotificationHub` (WS) y envía notificación push móvil con `FCMService` usando el campo `usuarios.fcm_token`.

---

## 5. Resumen de Endpoints de la API (`/api/v1`)

| Grupo | Prefijo | Operaciones Principales |
|---|---|---|
| **Auth** | `/auth` | `login`, `logout`, `me`, `heartbeat`, `request-code`, `reset-password`, `request-register-code`, `register-with-code` |
| **Reportes** | `/reportes` | CRUD, `bulk` delete, `/mapa`, `/stats`, `/ranking`, `/:id/view`, `/:id/historial`, comentarios, likes, compartir (repost), avistamientos |
| **Comentarios** | `/comentarios` | Likes de comentarios (`POST/GET /:comentario_id/likes`) |
| **Avistamientos** | `/avistamientos` | `PUT /:id/estado`, `DELETE /:id` |
| **Usuarios** | `/usuarios` | CRUD, `/menciones`, `/stats`, `/:id/password`, `/:id/permisos`, `/fcm-token`, `/:id/reportes`, `/:id/likes`, `/:id/compartidos`, `/:id/actividad` |
| **Roles** | `/roles` | CRUD de roles y permisos |
| **Amistades** | `/amistades` | Amigos, solicitar, recibidas, enviadas, estado, aceptar, rechazar, eliminar |
| **Chats** | `/chats` | Obtener/crear, listar, mensajes, marcar leídos, ocultar, **WS `/:id/ws`** |
| **Notificaciones** | `/notificaciones` | Listar, `unread-count`, marcar leída(s), ocultar/limpiar, `hard-delete`, **WS `/ws`** |
| **Moderación** | `/moderacion` | Ejecutar, listar, ver, revertir y eliminar acciones |
| **Denuncias** | `/denuncias` | Crear, listar, ver, actualizar estado |
| **Desbaneos** | `/solicitudes-desbaneo` | Crear apelación, ver mía, listar todas, resolver |
| **Maestros** | `/especies`, `/razas`, `/colores`, `/tamanios`, `/pelajes` | CRUD completo de catálogos |
| **Ubicación** | `/location` | `GET /reverse` (Nominatim) |
| **Admin** | `/admin` | `GET /stats` (dashboard consolidado) |
| **Swagger** | `/swagger/*any` | Documentación interactiva (fuera de `/api/v1`) |

### CORS (`router.go`)
Permite dinámicamente (`AllowOriginFunc`, `AllowCredentials: true`):
1. Cualquier origen local (`http://localhost:*`, `http://127.0.0.1:*`, `192.168.*`).
2. Cualquier dominio o subdominio `*.netlify.app`.
3. Cualquier origen configurado en la variable de entorno `ALLOWED_ORIGINS`.

---

## 6. Infraestructura, Variables de Entorno y Despliegue (Dokploy)

- **Backend (`huellitas`):** Docker en Dokploy (`PORT=8081`).
- **Base de Datos (`supabase`):** Stack Docker Compose separado en Dokploy (PostgreSQL 17, Studio, Kong, GoTrue, PostgREST, Realtime, Storage, Supavisor).
- **Frontends web:** Desplegados en Netlify.
- **Variables de entorno del Backend:**
  - `DATABASE_URL` (conexión PostgreSQL; en Dokploy, al estar en contenedores separados, apuntar al puerto expuesto del host/VPS, ej. `172.17.0.1:5432` o IP pública).
  - `PORT` (`8081` en producción y `.env` local; default `8080` en código).
  - `ALLOWED_ORIGINS` (lista separada por comas).
  - `JWT_SECRET` (firma de tokens JWT).
  - `RESEND_API_KEY`, `RESEND_FROM` (correo transaccional).
  - `CLOUDINARY_URL` (presente en `.env`, pero no consumida por el código Go actual).

### Advertencias importantes detectadas en el despliegue
1. **`Dockerfile` NO copia la carpeta `SP/`:** La etapa runtime solo copia `/huellitas-api` y `firebase-service-account.json`. Por lo tanto, en Dokploy el comando `filepath.Glob("SP/*.sql")` de `main.go` no encontrará ningún archivo y **no recargará los Stored Procedures automáticamente en producción**.
2. **`Dockerfile` expone `8080`:** Si el servicio corre en `PORT=8081`, conviene mantener alineado `EXPOSE 8081` (informativo) y el `Container Port` en Dokploy (`8081`).

---

## 7. Auditoría de Base de Datos y Discrepancias Encontradas

Se compararon `bd.md`, `docs/db_schema.md.md`, `docs/schema_completo.sql`, `cmd/api/main.go`, `internal/domain/entity/` y `SP/*.sql`.

### Estado de los documentos de BD
- **`bd.md` (raíz):** **Obsoleto.** Describe un esquema antiguo (ej. `rol varchar` en vez de `id_role uuid` + `roles`, `reportes_mascotas` con columnas viejas `tipo`, `raza`, `color` en vez de `id_especie`, `id_raza`, `caracteristicas jsonb`, etc.).
- **`docs/db_schema.md.md`:** **Parcialmente desactualizado.** Es el diccionario principal, pero le faltan tablas y columnas agregadas recientemente.
- **`docs/schema_completo.sql`:** **Parcialmente desactualizado.** Tiene 29 tablas, pero le faltan las 3 tablas más recientes.
- **`SP/*.sql`:** Contiene **30 funciones SQL** en total:
  - `sp_amistad.sql` (2): `fn_obtener_amigos_usuario`, `fn_buscar_usuarios_cercanos`
  - `sp_chats.sql` (5): `fn_enviar_mensaje`, `fn_obtener_o_crear_chat`, `fn_obtener_mensajes_chat`, `fn_obtener_mis_chats_v2`, `fn_ocultar_chat`
  - `sp_comentarios.sql` (3): `fn_obtener_comentarios_reporte`, `fn_crear_comentario`, `fn_eliminar_comentario`
  - `sp_dashboard.sql` (3): `fn_obtener_resumen_dashboard`, `fn_buscar_usuarios_admin`, `fn_obtener_estadisticas_dashboard`
  - `sp_denuncias.sql` (1): `fn_existe_denuncia_reciente`
  - `sp_ia.sql` (1): `fn_buscar_coincidencias_ia`
  - `sp_interacciones.sql` (2): `fn_toggle_like_reporte`, `fn_toggle_like_comentario`
  - `sp_notificaciones.sql` (3): `fn_obtener_usuarios_para_alerta_mascota`, `fn_marcar_notificaciones_leidas`, `fn_obtener_notificaciones_usuario`
  - `sp_reportes.sql` (10): `fn_obtener_feed_mascotas`, `fn_crear_reporte`, `fn_actualizar_reporte`, `fn_eliminar_reporte`, `fn_eliminar_reportes_bulk`, `fn_obtener_puntos_mapa`, `fn_obtener_reportes_gustados`, `fn_buscar_reportes_cercanos`, `fn_registrar_vista_reporte`, `fn_obtener_ranking_reportes`

### Tabla de Discrepancias Exactas

| Elemento | Código Real (`entity/` + `main.go`) | `db_schema.md.md` | `schema_completo.sql` | Impacto / Acción Recomendada |
|---|---|---|---|---|
| Tablas **`tamanios`**, **`pelajes`**, **`reporte_vistas_diarias`** | Existen (`main.go` las crea con DDL; `tamanios`/`pelajes` tienen entidades, repos, handlers y rutas) | **Faltan** | **Faltan** | Agregarlas a `db_schema.md.md`, `schema_completo.sql` y al bloque `AutoMigrate` |
| `reporte_mascotas`: `id_tamanio`, `id_pelaje`, `total_vistas` | Existen en `entity/reporte_mascota.go` y `main.go` | **Faltan** | **Faltan** | Actualizar ambos archivos |
| `reporte_mascotas`: `collar`, `collar_color`, `recompensa`, `monto_recompensa`, `eliminado`, estado `5=adopcion` | Existen en `entity/reporte_mascota.go` | **Faltan** | Sí existen | Actualizar `db_schema.md.md` |
| `usuarios.fcm_token` | Existe en `entity/usuario.go` y `main.go` | **Falta** | Sí existe | Actualizar `db_schema.md.md` |
| `usuarios.restricciones` | En `entity/usuario.go` es `RestriccionesMap` (`default:'{}'`, objeto JSONB) | Dice `DEFAULT '[]'` (array) | Dice `DEFAULT '[]'` (array) | Corregir a `DEFAULT '{}'::jsonb` (aunque `Scan()` soporta ambos formatos) |
| `avistamientos.estado` | En `entity/avistamiento.go` es `int` (`default:2`) | `bigint DEFAULT 2` | `INT DEFAULT 2` | **Bug en `main.go:179`:** el DDL dice `estado TEXT DEFAULT 'pendiente'`. En una BD creada desde cero por `main.go`, fallará el scan a `int` |
| `registro_usos.metadata` | En `main.go:125` crea `metadata JSONB DEFAULT '{}'` | **Falta** | **Falta** | Definir si se usa; agregar a `entity/registro_uso.go` y docs o eliminar del DDL |
| Nombre de tabla `amistad` vs `amistads` | `entity/amistad.go` no define `TableName()`, por lo que GORM pluraliza a **`amistads`** | Dice **`amistad`** | Dice **`amistads`** | Renombrar en `db_schema.md.md` a `amistads` |
| Bloque `db.AutoMigrate` (comentado en `main.go`) | No incluye `Tamanio` ni `Pelaje` | — | — | Añadirlos si se reactiva la automigración |
| `docs/guia.md` (anterior) | Solo cubría despliegue básico y `NotificationHub` | — | — | Reemplazado por esta guía actualizada |
