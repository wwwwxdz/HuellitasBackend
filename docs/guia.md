# Guía Completa de Arquitectura, Tecnologías y Conexiones — Huellitas al Rescate

> **Última auditoría:** basada en el estado real del código fuente en `Huellitas/` (Backend Go), `HuellitasNuxt/` (Frontend Web Vue/Nuxt), `PA/` (Panel Admin Angular) y `HuellitasMobil/` (App Móvil Flutter).

---

## 1. Visión General del Ecosistema y Cómo se Conecta Todo

El proyecto **Huellitas al Rescate** está compuesto por **1 backend central en Go**, **1 base de datos PostgreSQL (Supabase self-hosted)** y **3 clientes principales activos** (`HuellitasNuxt` en Vue/Nuxt como web pública, `PA` en Angular como panel admin y `HuellitasMobil` en Flutter como app móvil), apoyados en servicios externos para imágenes, correos, notificaciones push y geocodificación.

```mermaid
flowchart LR
    subgraph Clientes["Clientes"]
        VUE["HuellitasNuxt (Web Principal)<br/>Vue 3 + Nuxt"]
        PA["PA (Panel Admin)<br/>Angular 21 + SSR"]
        MOB["HuellitasMobil<br/>Flutter / Dart 3"]
    end

    subgraph Backend["Backend (Huellitas/)"]
        API["API REST (Gin)<br/>/api/v1/*"]
        WS_N["NotificationHub (WS)<br/>/api/v1/notificaciones/ws"]
        WS_C["ChatHub (WS)<br/>/api/v1/chats/:id/ws"]
        SWAG["Swagger UI<br/>/swagger/index.html"]
    end

    subgraph DB["Base de Datos (Dokploy)"]
        PG["PostgreSQL 17 (Supabase)<br/>PostGIS + pgvector + SPs"]
    end

    subgraph Externos["Servicios Externos"]
        CLD["Cloudinary<br/>(Almacenamiento de imágenes)"]
        RES["Resend<br/>(Emails de verificación y recuperación)"]
        FCM["Firebase Cloud Messaging<br/>(Push notifications móviles)"]
        NOM["Nominatim / OpenStreetMap<br/>(Geocodificación inversa)"]
    end

    VUE & PA & MOB -->|"HTTPS + JWT (Bearer)"| API
    VUE & PA & MOB -->|"WebSocket (?token=JWT)"| WS_N
    VUE & PA & MOB -->|"WebSocket (?token=JWT)"| WS_C
    VUE & PA & MOB -->|"Subida directa de imágenes"| CLD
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
| **`HuellitasNuxt/`** (Huellitas Vue — Web Principal) | **Vue 3, Nuxt, TypeScript, Sass, Leaflet, `ubigeo-peru`** | Frontend web principal actual (corre en `:4200` en local). Incluye alertas geográficas flotantes en tiempo real por WebSocket (`LiveMapAlertOverlay`), preferencias de notificación y mapa de cobertura, chat en tiempo real y colecciones. *(Reemplaza a `HW/` Angular y `HuellitasWeb/` Next.js, que quedaron como versiones legacy).* |
| **`PA/`** (Panel Admin) | Angular 21, Angular SSR (Express 5), Signals, Leaflet, `ubigeo-peru`, `ngx-skeleton-loader`, Vitest | Desplegado en Netlify (`pahuellitas.netlify.app`). Usa `ConfigService` + interceptors dinámicos (`urlInterceptor`, `authInterceptor`) y WebSockets. |
| **`HuellitasMobil/`** | Flutter (Dart `^3.11.5`), `dio`, `signals_flutter`, `web_socket_channel`, `flutter_map`, `geolocator`, `cloudinary_public`, `google_sign_in`, `flutter_facebook_auth`, `flutter_svg`, `firebase_messaging`, `awesome_notifications`, `home_widget`, `quick_actions` | App móvil con login social (Google/Facebook), notificaciones push FCM y locales, mapas OSM, preferencias de alertas sincronizadas, colecciones/guardados, widgets de inicio y subida directa a Cloudinary. |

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
        │   └── middleware/         # JWTAuth, JWTOptional, CheckRestricciones, RequierePermiso, AntiSpamRateLimit
        ├── persistence/            # Implementaciones PostgreSQL (GORM + llamadas a SPs)
        ├── service/                # email_service (Resend), fcm_service (Firebase), geocoding_service (Nominatim)
        └── ws/                     # notification_hub.go y chat_hub.go (singletons)
```

### ¿Qué ocurre al arrancar `cmd/api/main.go`?
1. Carga `.env` con `godotenv` (si no existe, usa variables del sistema como en Dokploy).
2. Se conecta a `DATABASE_URL` con `prepareThreshold=0` y `default_query_exec_mode=simple_protocol` (pensado para Supabase Pooler). Si falla con esos parámetros, reintenta con el DSN limpio.
3. Habilita extensiones `postgis` y `vector`.
4. Ejecuta parches DDL idempotentes (`ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, `CREATE TABLE IF NOT EXISTS` para `reporte_vistas_diarias`, `registro_usos`, `avistamientos`, `imagen_avistamientos`, `tamanios`, `pelajes`, `organizaciones`, `organizacion_miembros`, `eventos_organizacion`) y seeds mínimos (`roles`, `especies`, `razas`, `tamanios`, `pelajes`).
5. Lee y ejecuta todos los archivos `SP/*.sql` en PostgreSQL (**ver advertencia de Dockerfile en la Sección 6**).
6. El bloque `db.AutoMigrate(...)` está **comentado** actualmente (solo se mantiene preparado para creación inicial de un VPS vacío).
7. Instancia repositorios → casos de uso → servicios (`EmailService`, `FCMService`, `NominatimService`) → hubs WS (`NotificationHub`, `ChatHub`) → handlers → router Gin.
8. Levanta el servidor HTTP en `:PORT` (default `8080`, en `.env` / Dokploy `8081`).

---

## 4. Autenticación, Sesión, Permisos y Tiempo Real

### A. Login, Refresh Token, Logout y Recuperación
- **Registro con verificación por email:** `POST /api/v1/auth/request-register-code` → `POST /api/v1/auth/register-with-code` (y registro directo `POST /api/v1/usuarios`, donde solo un admin autenticado puede asignar `id_role`; en registro público siempre se fuerza rol `user`).
- **Recuperación de contraseña:** `POST /api/v1/auth/request-code` → `POST /api/v1/auth/reset-password` (mensaje unificado para evitar enumeración de cuentas).
- **Login:** `POST /api/v1/auth/login` valida contraseña con `bcrypt`, genera JWT (24h) firmado con `JWT_SECRET` (obligatorio al arranque) + **Refresh Token persistente (30 días, hash SHA-256 en `refresh_tokens`)**, actualiza `ultimo_login` y marca al usuario como **online**.
  - *Nota:* Se permite login a usuarios baneados para que obtengan un JWT y puedan apelar en `/solicitudes-desbaneo` (sin emitir `refresh_token`).
- **Renovación silenciosa:** `POST /api/v1/auth/refresh` valida y **rota** el `refresh_token` (un solo uso), verifica que el usuario no esté baneado y emite un nuevo par `{ token, refresh_token, usuario }`.
- **Logout:** `POST /api/v1/auth/logout` revoca el `refresh_token` (o todos los del usuario si no se envía), desconecta WebSockets y ejecuta `ClearUltimoPing` (`ultimo_ping = NULL`), marcando al usuario como **offline**.
- **Perfil actual:** `GET /api/v1/auth/me`.

### B. Middlewares de Seguridad (`internal/infrastructure/http/middleware/`)
- `JWTAuth`: Exige token válido (header `Authorization: Bearer ...` o query `?token=...` para WebSockets) y verifica `esta_baneado` en tiempo real contra BD con caché ligero de **15s** (`InitBanChecker` / `InvalidateBanCache`).
- `ResolveActiveOrganizacion`: Lee el header `X-Organization-ID`; si el usuario autenticado es miembro (`owner`/`admin`/`editor`) de esa organización aprobada, inyecta la organización en el `context.Context` para actuar con identidad separada (comentarios, respuestas y likes independientes en reportes/comentarios) manteniendo `id_usuario` para auditoría.
- `JWTOptional`: Permite acceso público pero identifica al usuario si envía token (ej. feed, comentarios, likes, mapa, registro desde Panel Admin).
- `CheckRestricciones`: Bloquea acciones si el usuario tiene restricciones temporales activas (`publicacion`, `comentario`, `chat`).
- `RequierePermiso` / `RequiereAlMenosUnPermiso`: Valida permisos granulares del rol o del usuario (`vista`, `accion`). Los roles `admin` tienen bypass.
- `RateLimitAuth` / `RateLimitAuthCodes` (`rate_limit_middleware.go`): Protección anti fuerza bruta en `/auth/login`, OAuth, `/auth/refresh`, `/usuarios` y códigos OTP de 6 dígitos (`429 Too Many Requests` + `Retry-After`).
- `AntiSpamRateLimit` (`rate_limit_middleware.go`): Protege `POST /reportes/:id/likes`, `POST /comentarios/:comentario_id/likes` y `POST /chats/:id/mensajes` contra spam en **2 pasos** respondiendo HTTP `429`:
  1. **1ra infracción (`nivel: "advertencia"`):** devuelve `mostrar_modal: true`, `titulo`, `mensaje` y `retry_after: 5` sin banear (ventana de gracia de 2 minutos).
  2. **2da infracción (`nivel: "bloqueo"`):** aplica bloqueo temporal de **10 minutos** (`bloqueado_hasta` en RFC3339 y `retry_after: 600`).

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

El endpoint HTTP `POST /api/v1/auth/heartbeat` sigue existiendo como **fallback** para clientes que no tengan WebSocket abierto. Además, `UpdateUltimoPing` aplica un **throttle en memoria de 60 segundos** por usuario para evitar escrituras redundantes en Supabase.

### D. Notificaciones Push (FCM)
El caso de uso `NotificacionUseCase` combina ambos canales: guarda en BD (`notificacions`), envía en vivo por `NotificationHub` (WS) y envía notificación push móvil con `FCMService` usando el campo `usuarios.fcm_token`.

### E. Integración con Google y Facebook (OAuth 2.0 + Auto-publicación en Página)

#### 1. Login / Registro con Google (`POST /api/v1/auth/google`)
- **Qué envía el Frontend:** `{ "access_token": "<token de Google OAuth>" }`.
- **Qué hace el Backend:**
  1. Verifica el token en `GET https://www.googleapis.com/oauth2/v3/userinfo` y exige `email` no vacío + `email_verified == true` (`401` si falla).
  2. Si `GOOGLE_CLIENT_ID` está configurada en el servidor, valida también en `tokeninfo` que `aud == GOOGLE_CLIENT_ID`.
  3. Busca el usuario por `email` (case-insensitive). Si no existe, lo crea automáticamente con rol `user`, `is_verificado = true`, `foto_perfil` de Google y contraseña aleatoria hasheada. Si existe y está baneado, responde `403`.
  4. Devuelve el mismo `LoginResponse` que `/auth/login`: `{ "token": "<JWT>", "usuario": { ... } }`.

#### 2. Login / Registro con Facebook (`POST /api/v1/auth/facebook`)
- **Qué envía el Frontend:** `{ "access_token": "<token de usuario del SDK de Facebook>" }` (obtenido con permisos `public_profile` y `email`).
- **Qué hace el Backend:**
  1. Consulta `GET https://graph.facebook.com/v20.0/me?fields=id,name,email,picture.type(large)&access_token=...` (`401` si es inválido o faltan `id`/`name`).
  2. Si la cuenta de Facebook no tiene correo asociado (`email` vacío), responde `400` con `"Tu cuenta de Facebook no tiene un correo electrónico asociado."`.
  3. Busca por `email`; si existe y está baneado responde `403`; si no tiene `foto_perfil`, la completa con `picture.data.url`. Si no existe, crea el usuario automáticamente con rol `user` y `is_verificado = true`.
  4. Devuelve el mismo `LoginResponse` (`{ "token": "<JWT>", "usuario": { ... } }`).

#### 3. Auto-publicación en Página de Facebook (`FacebookService`)
- Al crear un reporte (`POST /api/v1/reportes`), si `!esta_archivado`, `ReporteMascotaUseCase` lanza una goroutine en segundo plano (`publicarEnFacebook`) para no retrasar la respuesta HTTP.
- **Modo Webhook (`FB_WEBHOOK_URL`):** Si está configurada (ej. escenario en **Make.com** mientras la app de Meta no tenga Verificación del Negocio), envía un `POST` JSON con `id_reporte_mascota`, `estado`, `nombre`, `mensaje`, `caption`, `link`, `imagen_principal`, `imagenes[]` y `fotos[]` (`[{"url": "..."}]`) para publicar en el muro con todas las imágenes.
- **Modo Graph API directo (`FB_PAGE_ID` + `FB_PAGE_ACCESS_TOKEN`):** Si `FB_WEBHOOK_URL` está vacío, publica directamente en `POST https://graph.facebook.com/v20.0/{FB_PAGE_ID}/feed` (subiendo primero cada imagen con `published=false` a `/{FB_PAGE_ID}/photos` y adjuntándolas con `attached_media[...]`), apuntando a `${FRONTEND_URL}/pets/{id_reporte_mascota}`.
- **Qué necesita saber el Frontend:**
  - Para **Login social**: el front solo obtiene el `access_token` del usuario (SDK de Google o Facebook) y lo envía a `POST /api/v1/auth/google` o `POST /api/v1/auth/facebook`, guardando el `token` JWT devuelto igual que en el login normal.
  - Para **Auto-publicación en Página**: el front **no envía ni guarda nada extra** (`FB_PAGE_ID` y `FB_PAGE_ACCESS_TOKEN` viven únicamente en el backend); basta con crear el reporte normal vía `POST /api/v1/reportes`.

---

## 5. Resumen de Endpoints de la API (`/api/v1`)

| Grupo | Prefijo | Operaciones Principales |
|---|---|---|
| **Auth** | `/auth` | `login`, `google`, `facebook`, `refresh` (rotación 30d), `logout`, `me`, `heartbeat`, `request-code`, `reset-password`, `request-register-code`, `register-with-code` |
| **Reportes** | `/reportes` | CRUD (`?view=card`, filtros `?ubicacion=&departamento=&provincia=&distrito=` sin tildes), `POST /:id/reunir` (historia/foto de reencuentro + ayudante), `bulk` delete, `/mapa`, `/stats`, `/ranking`, `/:id/view`, `/:id/historial`, comentarios recursivos (`?page=&limit=`, borrado propio/staff), likes (anti-spam 429), compartir (repost), guardar/mover en colección, avistamientos (`UsuarioResumenDTO` sin N+1) |
| **Colecciones y Guardados** | `/colecciones`, `/guardados` | CRUD de colecciones (`/colecciones`), guardados por colección (`/colecciones/:id/guardados` con `?view=card`), colecciones públicas de usuario (`/usuarios/:id/colecciones`), listado general (`/guardados` con `?view=card`) |
| **Organizaciones Aliadas** | `/organizaciones` | Directorio público (`GET ""` filtrable por `tipo`, `ubicacion`, `lat/lng/radio`), perfil público (`GET /:id` por `slug` o `UUID`), postulación (`POST /solicitud` crea organización en `pendiente` + `owner` en transacción con límite antispam), `GET /mis-organizaciones`, edición (`PATCH /:id`), gestión de miembros (`GET/POST /:id/miembros`, `DELETE /:id/miembros/:user_id`), creación de eventos (`POST /:id/eventos` valida membresía + estado `aprobado`) |
| **Eventos y Campañas** | `/eventos` | Listado público paginado (`GET ""` filtrable por `tipo`, `ubicacion`, `id_organizacion`, `solo_proximos`), detalle (`GET /:id`), historial transparente de cambios (`GET /:id/historial` público sin datos personales del voluntario, o completo para miembros/staff), edición/cierre (`PATCH /:id`) y soft delete (`DELETE /:id`) con registro automático de diff campo por campo en `historial_eventos_organizacion` |
| **Comentarios** | `/comentarios` | Likes de comentarios (`POST/GET /:comentario_id/likes`; `POST` toma usuario del JWT y aplica anti-spam 429) |
| **Avistamientos** | `/avistamientos` | `PUT /:id/estado`, `DELETE /:id` |
| **Usuarios** | `/usuarios` | CRUD (incluye `foto_portada`), `/menciones`, `/stats`, `/:id/password`, `/:id/permisos`, `/fcm-token`, `/:id/reportes` (`?view=card`), `/:id/likes` (`?view=feed`, `?page=&limit=`), `/:id/compartidos` (`?view=feed`), `/:id/actividad` |
| **Roles** | `/roles` | CRUD de roles y permisos |
| **Amistades** | `/amistades` | Amigos, solicitar, recibidas, enviadas, estado, aceptar, rechazar, eliminar |
| **Chats** | `/chats` | Obtener/crear, listar, `unread-count`, mensajes (`MensajeDTO` con `UsuarioResumenDTO` + `ReporteMascotaCardDTO`, anti-spam 429), marcar leídos, ocultar, **WS `/:id/ws`** |
| **Notificaciones** | `/notificaciones` | Listar (incluye `foto_mascota` resuelta en 1 batch SQL sobre `imagen_mascota`), `unread-count`, marcar leída(s), ocultar/limpiar, `hard-delete`, **WS `/ws`** |
| **Moderación** | `/moderacion` | Ejecutar, listar, ver, revertir y eliminar acciones |
| **Denuncias** | `/denuncias` | Crear, listar, ver, actualizar estado |
| **Desbaneos** | `/solicitudes-desbaneo` | Crear apelación, ver mía, listar todas, resolver |
| **Maestros** | `/especies` (con `icono_url`), `/razas`, `/colores` (con `hex`), `/tamanios`, `/pelajes` | CRUD completo de catálogos |
| **Ubicación** | `/location` | `GET /reverse` (Nominatim), `GET /ip` (geolocalización por IP con caché 30 min + fallback `ip-api.com` → `ipwho.is`) |
| **Inteligencia Artificial** | `/ia` | `POST /comparar` (JSON o multipart + Etapa 2 VLM opcional), `GET /cuota`, `GET /historial`, `POST /indexar-pendientes` (Admin) |
| **Sistema / Salud** | `/health`, `/api/v1/health` | Healthcheck de PostgreSQL + `HuellitasIA` con latencia en ms (`200 ok/degraded`, `503 error`) |
| **Admin** | `/admin` | `GET /stats` (dashboard consolidado), `GET /organizaciones?estado=` (bandeja de solicitudes aliadas), `PATCH /organizaciones/:id/revisar` (`aprobar` / `rechazar` / `suspender` + notificación `ORGANIZACION` al creador), `GET /eventos` (bandeja admin con filtro de estado/eliminados), `PATCH /eventos/:id/estado` y `DELETE /eventos/:id` (moderación con motivo registrado en historial) |
| **Swagger** | `/swagger/*any` | Documentación interactiva (fuera de `/api/v1`) |

### CORS (`router.go`)
Permite dinámicamente (`AllowOriginFunc`, `AllowCredentials: true`, `MaxAge: 24 * time.Hour` → `Access-Control-Max-Age: 86400`):
1. Cualquier origen local (`http://localhost:*`, `http://127.0.0.1:*`, `192.168.*`).
2. Cualquier dominio o subdominio `*.netlify.app`.
3. Cualquier origen configurado en la variable de entorno `ALLOWED_ORIGINS`.

---

## 6. Infraestructura, Variables de Entorno y Despliegue (Render / Supabase / Netlify → Dokploy)

- **Entorno actual:** Backend Go en **Render**, Base de Datos **PostgreSQL + PostGIS + `pgvector` en Supabase Cloud**, Frontends en **Netlify**, y puente temporal de Facebook en **Make.com** (`FB_WEBHOOK_URL`).
- **Despliegue objetivo (producción unificada):** **Dokploy** (Frontend con dominio propio + Backend Go + `HuellitasIA` en Rust por red interna Docker + Postgres con `pgvector`/PostGIS).
- **Variables de entorno del Backend:**
  - `DATABASE_URL` (conexión PostgreSQL; en Dokploy, al estar en contenedores separados, apuntar al puerto expuesto del host/VPS, ej. `172.17.0.1:5432` o IP pública).
  - `PORT` (`8081` en producción y `.env` local; default `8080` en código).
  - `ALLOWED_ORIGINS` (lista separada por comas).
  - `JWT_SECRET` (firma de tokens JWT).
  - `RESEND_API_KEY`, `RESEND_FROM` (correo transaccional).
  - `GOOGLE_CLIENT_ID` (opcional; valida audiencia `aud` en `POST /api/v1/auth/google`).
  - `FB_PAGE_ID`, `FB_PAGE_ACCESS_TOKEN`, `FRONTEND_URL`, `FB_WEBHOOK_URL` (publicación automática en la Página de Facebook al crear reportes; si `FB_WEBHOOK_URL` está definida, envía el JSON a Make.com/Zapier en lugar de usar Graph API directo).
  - `IA_SERVICE_URL`, `IA_API_KEY` (conexión interna hacia el microservicio Rust `HuellitasIA` para embeddings `pgvector` y Etapa 2 VLM).
  - `CLOUDINARY_URL` (presente en `.env`, pero no consumida por el código Go actual).

### Notas de despliegue
1. **`Dockerfile`:** Copia `/huellitas-api` y la carpeta `./SP` al runtime para que `main.go` recargue los Stored Procedures automáticamente en producción.
2. **`Dockerfile` expone `8080`:** Si el servicio corre en `PORT=8081`, mantener alineado el `Container Port` en Dokploy (`8081`).

---

## 7. Auditoría de Base de Datos y Estado de Documentos

Se compararon `docs/db_schema.md.md`, `docs/schema_completo.sql`, `cmd/api/main.go`, `internal/domain/entity/` y `SP/*.sql`:

- **`docs/db_schema.md.md` y `docs/schema_completo.sql`:** Sincronizados con el código real (38 tablas documentadas, incluyendo `refresh_tokens`, `tamanios`, `pelajes`, `colecciones`, `guardado_reportes`, `reporte_vistas_diarias`, `organizaciones`, `organizacion_miembros`, `eventos_organizacion`, `historial_eventos_organizacion`, columnas de recordatorios y reencuentros en `reporte_mascotas`, `usuarios.fcm_token`, `usuarios.restricciones DEFAULT '{}'`, `registro_usos.metadata` y `amistads`).
- **Workers en segundo plano (`internal/infrastructure/worker/`):** `ReporteRecordatorioWorker` se ejecuta cada 6 horas (`RECORDATORIO_INTERVAL_HOURS`), procesando lotes de hasta 50 reportes abiertos de 15 y 30 días con bloqueo optimista en BD (`recordatorio_nivel`) y enviando notificación (`RECORDATORIO_REPORTE`) + correo HTML vía Resend.
- **Pruebas automatizadas (`go test ./...`):** 13 pruebas unitarias cubriendo `auth` (login + rotación de refresh tokens + baneo), `comentarios` (árbol y notificaciones), `avistamientos` (anti-IDOR), `reportes` (`MarcarReunido`), `worker` (recordatorios 15/30 días) y `health` (`200`/`503`).
- **`cmd/api/main.go`:** Corregido `avistamientos.estado` a `INT DEFAULT 2` para coincidir con `entity.Avistamiento` y `schema_completo.sql`.
- **`SP/*.sql`:** Contiene **33 funciones SQL** en total (se eliminó `sp_amistad.sql` sin uso y se añadieron `sp_colecciones.sql`, `sp_compartidos.sql`, `fn_obtener_stats_usuario`, `fn_enriquecer_denuncias` y `fn_enriquecer_moderaciones`):
  - `sp_chats.sql` (5): `fn_enviar_mensaje`, `fn_obtener_o_crear_chat` (incluye `u1_ultimo_ping`/`u2_ultimo_ping` en 1 viaje), `fn_obtener_mensajes_chat`, `fn_obtener_mis_chats_v2`, `fn_ocultar_chat`
  - `sp_colecciones.sql` (1): `fn_obtener_colecciones_usuario` (colecciones + conteo activo + portada vía `LATERAL` en 1 solo viaje)
  - `sp_comentarios.sql` (3): `fn_obtener_comentarios_reporte`, `fn_crear_comentario`, `fn_eliminar_comentario`
  - `sp_compartidos.sql` (1): `fn_obtener_compartidos_usuario` (elimina N+1 de compartidos usando `total_likes`/`total_comentarios` O(1) en 1 viaje)
  - `sp_dashboard.sql` (4): `fn_obtener_resumen_dashboard`, `fn_buscar_usuarios_admin` (incluye `dni_verificado`/`is_verificado` en 1 viaje), `fn_obtener_estadisticas_dashboard` (métricas de `usuarios` y `reporte_mascotas` consolidadas en 1 scan cada una con `FILTER`), `fn_obtener_stats_usuario` (consolida los 3 conteos de perfil en 1 llamada)
  - `sp_denuncias.sql` (3): `fn_existe_denuncia_reciente`, `fn_enriquecer_denuncias` (resuelve objetivos de toda la página de denuncias en 1 viaje, eliminando N+1 de 60–200 queries), `fn_enriquecer_moderaciones` (resuelve `nombre_objetivo` en auditoría en 1 viaje)
  - `sp_ia.sql` (1): `fn_buscar_coincidencias_ia` (búsqueda híbrida `pgvector` + especie + estado + PostGIS `ST_DWithin` + agrupación multi-foto `DISTINCT ON` por reporte + filtro `vector_dims` para convivir `768d` y `384d`)
  - `sp_interacciones.sql` (2): `fn_toggle_like_reporte`, `fn_toggle_like_comentario`
  - `sp_notificaciones.sql` (3): `fn_obtener_usuarios_para_alerta_mascota`, `fn_marcar_notificaciones_leidas`, `fn_obtener_notificaciones_usuario` (conteos en 1 scan + `foto_mascota` vía `LATERAL` en 1 viaje)
  - `sp_reportes.sql` (10): `fn_obtener_feed_mascotas` (paginación CTE `pagina` previa a `EXISTS(like_reportes)` + `total_comentarios` O(1)), `fn_crear_reporte`, `fn_actualizar_reporte`, `fn_eliminar_reporte`, `fn_eliminar_reportes_bulk`, `fn_obtener_puntos_mapa` (índice GIST + `LATERAL` foto principal), `fn_obtener_reportes_gustados` (CTE `pagina` + `total_comentarios` O(1)), `fn_buscar_reportes_cercanos`, `fn_registrar_vista_reporte`, `fn_obtener_ranking_reportes` (Top N primero en CTE antes de JOINs y fotos)

---

## 8. Módulo de Visión Artificial (`HuellitasIA` + `pgvector`)

El backend Go se comunica internamente con el microservicio Rust **`HuellitasIA`** (`IA_SERVICE_URL` + `IA_API_KEY`) mediante `internal/infrastructure/service/ia_service.go`:

1. **Indexación automática al crear o editar reportes (`mascota_usecase.go`):**
   - Tanto en `Create` (`POST /api/v1/reportes`) como en `Update` (`PUT /api/v1/reportes/:id`), se lanza una goroutine (`go uc.indexarEnIA(...)`) que procesa **todas las imágenes** del reporte (soporte multi-foto), solicita su embedding a `HuellitasIA` (`POST /embed`) y guarda `embedding` + `embedding_modelo` en `imagen_mascota`.
   - No bloquea ni demora la respuesta al usuario.
2. **Escalabilidad con índices `HNSW` parciales (`cmd/api/main.go`):**
   - Al arrancar, `main.go` asegura `idx_imagen_mascota_embedding_hnsw_768` (`dinov2-base-fp32-onnx`) e `idx_imagen_mascota_embedding_hnsw_384` (`dinov2-small-fp32-onnx`) para que `pgvector` resuelva búsquedas entre decenas de miles de fotos en pocos milisegundos.
3. **Búsqueda visual híbrida (`POST /api/v1/ia/comparar`):**
   - Valida cuota en `limite_comparacion_usuarios` (roles `admin`/`moderator` tienen bypass), registra intento en `intento_comparacions`, genera el vector vía `HuellitasIA` (acepta `multipart/form-data` o `image_url` + parámetro opcional `modelo`), ejecuta `fn_buscar_coincidencias_ia`, aplica calibración realista de porcentaje (`similitud_pct`) y opcionalmente ejecuta la **Etapa 2 (Juez Visual Facial VLM)** sobre el Top 3 (`usar_vlm: true`).
   - Guarda coincidencias en `coincidencia_comparacions`.
4. **Migración de reportes antiguos (`POST /api/v1/ia/indexar-pendientes`):**
   - Endpoint solo para staff (`dashboard:leer`) que indexa en lotes las imágenes de reportes creados antes de activar `HuellitasIA` (o al cambiar de modelo `768d ↔ 384d`).

---

## 9. Optimización de Payloads y DTOs Ligeros

Para mantener tiempos de respuesta bajos en móvil y web sin romper compatibilidad con clientes previos, los listados soportan proyecciones ligeras:

- **Feed y reportes de usuario:** `GET /api/v1/reportes?view=card` y `GET /api/v1/usuarios/:id/reportes?view=card` devuelven `ReporteMascotaCardDTO`; `GET /api/v1/usuarios/:id/reportes?view=feed` devuelve `ReporteMascotaFeedDTO` (incluye `tipo`, `raza`, `imagenes: string[]` y `UsuarioResumenDTO`).
- **Perfil público ligero:** `GET /api/v1/usuarios/:id?view=profile` devuelve `UsuarioPerfilPublicoDTO` (solo datos públicos + `RoleResumenDTO`, sin `email`, `telefono`, GPS, `preferencias_notificacion`, `permisos` ni conteos de denuncias).
- **Likes y compartidos de perfil:** `GET /api/v1/usuarios/:id/likes?view=feed` (`LikeReporteFeedItemDTO`) y `GET /api/v1/usuarios/:id/compartidos?view=feed` (`CompartidoReporteFeedItemDTO`).
- **Guardados y colecciones:** `GET /api/v1/guardados?view=card` y `GET /api/v1/colecciones/:id/guardados?view=card` (`GuardadoReporteCardDTO`).
- **Chats y avistamientos:** `MensajeDTO` usa `UsuarioResumenDTO` + `ReporteMascotaCardDTO`; `AvistamientoDTO` usa `UsuarioResumenDTO` aprovechando preload en memoria sin consultas N+1.
- **Notificaciones, Chats, Colecciones y Compartidos:** `fn_obtener_notificaciones_usuario` resuelve conteos y `foto_mascota` (`LATERAL`) en 1 viaje; `fn_obtener_o_crear_chat` incluye `ultimo_ping` en 1 viaje; `fn_obtener_colecciones_usuario` trae conteo y portada en 1 viaje; `fn_obtener_compartidos_usuario` elimina el N+1 de compartidos; y `fn_buscar_usuarios_admin` retorna `dni_verificado`/`is_verificado` sin segunda consulta.
- **Middlewares y UseCases sin consultas redundantes:** `RequierePermiso` y `CheckRestricciones` usan `UsuarioRepository.GetForAuth` (sin conteos de denuncias) y memorizan el usuario en el `gin.Context` del request (de hasta 8 queries → 1 query por petición). Todos los chequeos internos de rol/existencia (`mascota`, `ia`, `chat`, `amistad`, `avistamiento`, `solicitud_desbaneo`, `auth/refresh`, `system_config`) usan `GetForAuth` o `GetBasicByID`. `ResolveActiveOrganizacion` valida organización aprobada + rol del miembro en 1 solo `JOIN` (`GetApprovedForMember`), y eventos + historial persisten en transacciones atómicas (`CreateWithHistorial`, `UpdateWithHistorial`, `SoftDeleteWithHistorial`).
- **Detalle de reportes, Panel Admin y Pool de BD:** `cmd/api/main.go` configura el pool PostgreSQL (`MaxOpenConns=20`, `MaxIdleConns=10`, `ConnMaxLifetime=30m`, `ConnMaxIdleTime=5m`, `PrepareStmt=false`, `prepareThreshold=0`) ideal para Supabase Transaction Pooler; `FindByID` eliminó los 4 `Preload("Chat*")` sin uso; `GetImageURLsByReportIDs` consolida 5 queries en 1 `UNION ALL`; `Incrementar/DecrementarLikes` y `Comentarios` ejecutan 1 solo `UPDATE` atómico; `denuncia_usecase` (`fn_enriquecer_denuncias`) y `moderacion_usecase` (`fn_enriquecer_moderaciones`) resuelven todos los objetivos de la página en 1 viaje; y `main.go` asegura índices compuestos + GIST (`idx_reporte_mascotas_ubicacion_gist`, `compartido_reportes`, `guardado_reportes`, `imagen_mascota`, `avistamientos`, `denuncia`, `registro_moderacions`, `registro_usos`).
