# 🎓 Guía Técnica Integral para Titulación — Huellitas al Rescate

> Documento de referencia técnica basado en el código real de los 5 repositorios activos del ecosistema: `Huellitas/` (Backend Go), `HuellitasIA/` (Microservicio IA en Rust), `HuellitasNuxt/` (Web Pública), `PA/` (Panel Administrativo) y `HuellitasMobil/` (App Móvil Flutter).  
> Diseñado para sustentar **qué tecnologías se eligieron, dónde corre cada componente, cómo se conectan y por qué se tomó cada decisión arquitectónica**.

---

## 1. Visión General del Ecosistema y Dónde Corre Cada Componente

**Huellitas al Rescate** es una plataforma distribuida compuesta por **1 backend principal**, **1 microservicio de visión artificial**, **1 base de datos geoespacial/vectorial** y **3 clientes multiplataforma** (Web pública, Panel de administración y App móvil), integrados con servicios cloud especializados.

```mermaid
flowchart TB
    subgraph Clientes["Capa de Presentación (Clientes)"]
        WEB["HuellitasNuxt<br/>Web Pública (Vue 3 + Nuxt)<br/>Hosting: Netlify / Dokploy"]
        ADMIN["PA (Panel Admin)<br/>Angular 21 + SSR<br/>Hosting: Netlify (pahuellitas.netlify.app)"]
        MOB["HuellitasMobil<br/>App Móvil (Flutter / Dart 3)<br/>Android / iOS + Shorebird OTA"]
    end

    subgraph Backend["Capa de Servicios (Contenedores Docker)"]
        API["Huellitas API (Go + Gin)<br/>REST /api/v1 + 2 Hubs WebSocket<br/>Hosting: Render → Dokploy (VPS)"]
        IA["HuellitasIA (Rust + Axum)<br/>ONNX Runtime (YOLOv8n + DINOv2)<br/>Red interna Docker"]
    end

    subgraph Data["Capa de Datos"]
        PG["PostgreSQL 17 (Supabase)<br/>33 tablas + 30 Stored Procedures<br/>PostGIS + pgvector (HNSW)"]
    end

    subgraph Externos["Servicios Externos"]
        CLD["Cloudinary<br/>Almacenamiento y CDN de imágenes"]
        RES["Resend<br/>Correos transaccionales (OTP)"]
        FCM["Firebase Cloud Messaging (FCM)<br/>Notificaciones Push móviles"]
        OAUTH["Google & Facebook OAuth 2.0<br/>Login social + Autopublicación FB"]
        OSM["OpenStreetMap / Nominatim<br/>Mapas y geocodificación inversa"]
    end

    WEB & ADMIN & MOB -->|"HTTPS + JWT Bearer"| API
    WEB & ADMIN & MOB -->|"WebSocket (?token=JWT)"| API
    WEB & ADMIN & MOB -->|"Subida directa de fotos"| CLD
    API -->|"GORM + pgx + SPs SQL"| PG
    API -->|"HTTP interno + API Key"| IA
    API -->|"SDK resend-go"| RES
    API -->|"Firebase Admin SDK"| FCM
    API -->|"Validación OAuth / Graph API"| OAUTH
    API -->|"HTTP GET /reverse"| OSM
    FCM -.->|"Push nativo"| MOB
```

### Mapa rápido de despliegue (¿Dónde corre cada cosa?)

| Componente | Proyecto | Tecnología | Entorno actual / Producción objetivo |
|---|---|---|---|
| **Backend API + WebSockets** | `Huellitas/` | Go (`1.25.6` / Docker `1.26-alpine`) + Gin | Render (actual) → **Dokploy en VPS (Docker)**, puerto `8081` |
| **Microservicio de IA** | `HuellitasIA/` | Rust (`edition 2024`) + Axum + ONNX Runtime | Contenedor Docker interno en **Dokploy** (comunicación privada con Go) |
| **Base de Datos** | PostgreSQL | PostgreSQL 17 + **PostGIS** + **pgvector** | Supabase Cloud (actual) → **Supabase / Postgres self-hosted en Dokploy** |
| **Web Pública** | `HuellitasNuxt/` | Vue 3 + Nuxt + TypeScript + Sass | Netlify / **Dokploy** (puerto local `:4200`) |
| **Panel Administrativo** | `PA/` | Angular 21 + SSR (Express 5) | **Netlify** (`pahuellitas.netlify.app`) |
| **App Móvil** | `HuellitasMobil/` | Flutter (Dart `^3.11.5`) | Android / iOS con actualizaciones OTA vía **Shorebird** |

---

## 2. Backend Principal (`Huellitas/` — Go + Clean Architecture)

### ¿Por qué se eligió Go?
1. **Concurrencia nativa y bajo consumo de RAM:** El sistema mantiene conexiones simultáneas de WebSocket (chat y notificaciones en vivo), goroutines para indexar fotos en IA, envío de correos y alertas geográficas masivas. Go maneja miles de goroutines con una fracción de la memoria que requeriría Node.js o Java.
2. **Binario compilado y despliegue ligero:** El `Dockerfile` multi-stage genera un binario estático sobre Alpine Linux, arrancando en milisegundos en contenedores Docker.
3. **Tipado estático y mantenibilidad:** Reduce errores en tiempo de ejecución en flujos críticos (permisos, moderación, coordenadas y consultas SQL).

### Arquitectura interna: Clean Architecture (4 capas)
- **`internal/domain/` (`entity`, `repository`, `service`):** Modelos de negocio puros e interfaces (sin acoplamiento a frameworks ni a PostgreSQL).
- **`internal/application/` (`usecase`, `dto`):** Reglas de negocio (reportes, comentarios, avistamientos, chat, moderación, IA, notificaciones) y DTOs optimizados.
- **`internal/infrastructure/` (`http`, `persistence`, `service`, `ws`):** Implementaciones concretas: rutas Gin, repositorios PostgreSQL/GORM, clientes Resend/FCM/Nominatim/IA y hubs WebSocket.
- **`SP/` (Stored Procedures):** 9 archivos SQL con 30 funciones PL/pgSQL que `cmd/api/main.go` sincroniza automáticamente al arrancar.

### Librerías clave del Backend y por qué se usan

| Tecnología / Librería | Versión | ¿Para qué se usa y por qué? |
|---|---|---|
| **Gin (`gin-gonic/gin`)** | `v1.12.0` | Framework HTTP de altísimo rendimiento, middleware encadenable y binding/validación automática de JSON. |
| **GORM + `pgx/v5`** | `v1.31.1` / `v1.6.0` | ORM para CRUDs simples combinado con SQL nativo y Stored Procedures (`Raw`) en consultas complejas o críticas de rendimiento. Configurado con `simple_protocol` para compatibilidad con Supabase Transaction Pooler. |
| **JWT + Refresh Token (`jwt/v5` + `refresh_tokens`)** | `v5.3.1` | Access Token JWT (24h) + **Refresh Token persistente (30 días, hash SHA-256 en BD con rotación de un solo uso)** vía `POST /api/v1/auth/refresh`. Combinado con verificación en vivo de baneo (`banCache` 15s) para revocar acceso inmediato sin sacrificar velocidad. |
| **`bcrypt` (`x/crypto`)** | `v0.51.0` | Hashing adaptativo de contraseñas resistente a fuerza bruta. |
| **Gorilla WebSocket** | `v1.5.3` | 2 hubs singleton en tiempo real: `NotificationHub` (alertas + presencia online/offline con ping/pong cada 30s) y `ChatHub` (mensajería 1-a-1 instantánea). |
| **Swaggo (`gin-swagger`)** | `v1.16.6` | Documentación OpenAPI autogenerada en `/swagger/index.html` para sincronizar contratos con los 3 frontends. |

---

## 3. Base de Datos (`PostgreSQL 17` + `PostGIS` + `pgvector`)

### ¿Por qué PostgreSQL y no una BD NoSQL o varias BDs separadas?
Un solo motor **PostgreSQL 17** resuelve **tres necesidades distintas** sin duplicar infraestructura ni perder consistencia ACID:
1. **Datos relacionales (33 tablas):** Usuarios, roles/permisos, reportes, comentarios recursivos, avistamientos, chats, denuncias, moderación, colecciones y métricas.
2. **Geolocalización con `PostGIS`:** Columna `geography(Point, 4326)` en `usuarios` y `reporte_mascotas` para búsquedas por radio exacto en metros (`ST_DWithin`) y alertas de mascotas perdidas cerca de tu zona.
3. **Búsqueda vectorial de IA con `pgvector`:** Columna `vector` en `imagen_mascota` con índices **HNSW parciales** (`768d` y `384d`), permitiendo buscar similitud visual por distancia coseno en milisegundos combinada con filtros SQL (especie, estado y distancia geográfica).

### ¿Por qué usamos 30 Stored Procedures (`SP/*.sql`)?
- **Atomicidad sin race conditions:** Toggle de likes (`fn_toggle_like_reporte`, `fn_toggle_like_comentario`) y contadores incrementales $O(1)$ al crear o eliminar comentarios.
- **Consultas recursivas eficientes:** El árbol de comentarios y respuestas a respuestas (`WITH RECURSIVE` en `fn_obtener_comentarios_reporte` y `fn_eliminar_comentario`) se resuelve en un único viaje a base de datos con protección contra ciclos.
- **Menor latencia de red:** Especialmente importante al conectarse a Supabase remoto o contenedores separados.

---

## 4. Microservicio de Inteligencia Artificial (`HuellitasIA/` — Rust)

### ¿Por qué Rust en lugar de Python para producción?
Aunque el ecosistema de IA suele hacerse en Python (FastAPI/PyTorch), en producción Python consume mucha RAM y sufre con el GIL bajo concurrencia. Por eso:
- **Python (`export_model.py`)** se usó solo offline para exportar los modelos a formato estándar **ONNX**.
- **Rust (`Axum 0.8` + `Tokio` + `ort` ONNX Runtime)** ejecuta la inferencia en producción: binario nativo, latencia mínima, memoria controlada y despliegue en un contenedor pequeño junto al backend Go.

### Pipeline de visión artificial (¿Cómo funciona la búsqueda por foto?)
1. **Detección / Recorte (`YOLOv8n`):** Localiza la mascota dentro de la foto para ignorar el fondo.
2. **Extracción de Embeddings (`DINOv2` — `768d` / `384d`):** Convierte las características visuales de la mascota en un vector numérico normalizado.
3. **Indexación asíncrona:** Al crear o editar un reporte, Go lanza una goroutine en segundo plano que vectoriza todas las fotos del reporte sin hacer esperar al usuario.
4. **Búsqueda híbrida (`POST /api/v1/ia/comparar`):** Compara el vector de consulta contra `pgvector` + filtro de especie + estado + radio PostGIS, agrupa por reporte (soporte multi-foto) y opcionalmente pasa el Top 3 por un juez visual **VLM (Etapa 2)** para mayor precisión.

---

## 5. Servicios Externos (Correo, Imágenes, Push, Mapas y Redes)

| Servicio | ¿Qué herramienta se usa? | ¿Cómo funciona y por qué se eligió? |
|---|---|---|
| **Correos transaccionales** | **Resend** (`resend-go/v3`) | Envía códigos OTP de 6 dígitos para verificación de registro (`/auth/request-register-code`) y recuperación de contraseña (`/auth/request-code`). Se eligió por su API REST moderna, alta entregabilidad y SDK oficial ligero en Go (sin lidiar con SMTP lento ni puertos bloqueados en la nube). |
| **Almacenamiento de imágenes** | **Cloudinary** | **Arquitectura Direct-to-Cloud:** Los clientes (Web, Admin y Móvil) suben la foto directo a Cloudinary con `uploadPreset` y solo envían la URL al backend Go. **Por qué:** evita saturar el ancho de banda y RAM del servidor Go procesando binarios, y Cloudinary entrega CDN global + redimensionamiento automático (`CloudinaryUrl.avatar`, thumbnails). |
| **Notificaciones Push** | **Firebase Cloud Messaging (FCM)** | El backend guarda `usuarios.fcm_token` y envía alertas mediante `firebase-admin` (incluso en multicast en lotes de 500 para alertas cercanas). **Por qué:** estándar gratuito y confiable para despertar apps Android/iOS en segundo plano cuando el WebSocket está cerrado. |
| **Mapas y Geocodificación** | **OpenStreetMap + Nominatim + `ubigeo-peru`** | Mapas con **Leaflet** (Web/Admin) y **`flutter_map`** (Móvil), geocodificación inversa vía `GET /api/v1/location/reverse` (Nominatim) y división política oficial del Perú (`departamento/provincia/distrito`). **Por qué:** 100% gratuito sin costos por carga de mapa ni tarjetas de Google Maps API. |
| **Login Social y Difusión** | **Google OAuth 2.0 + Facebook OAuth + Facebook Page / Make.com** | El cliente obtiene `access_token` de Google o Facebook y el backend lo valida contra `googleapis.com` / `graph.facebook.com` antes de emitir el JWT propio. Además, al crear un reporte público, el backend publica automáticamente el caso en la página de Facebook (vía Graph API o webhook a Make.com) para multiplicar el alcance comunitario. |

---

## 6. App Móvil (`HuellitasMobil/` — Flutter)

### ¿Por qué Flutter?
Permite compilar a código nativo ARM para **Android e iOS desde un solo código base en Dart**, manteniendo 60/120 fps en mapas interactivos, feeds con imágenes y animaciones fluidas, ideal para un equipo pequeño.

### Stack y paquetes clave en Móvil (¿Qué usamos y por qué?)

| Paquete (`pubspec.yaml`) | Versión | ¿Para qué se usa y por qué se eligió? |
|---|---|---|
| **Flutter / Dart SDK** | `^3.11.5` | Base multiplataforma nativa con arquitectura modular por features (`lib/features/feed`, `chat`, `notifications`, `auth`, `profile`, `ia`, `map`). |
| **`signals_flutter`** | `^6.3.0` | **Gestión de estado reactiva.** Reconstruye únicamente los widgets envueltos en `Watch(...)` que dependen de un signal, evitando boilerplate excesivo (como BLoC) y renders innecesarios. |
| **`dio`** | `^5.4.1` | Cliente HTTP avanzado con interceptores centralizados para inyectar el JWT, manejar errores (`401`, `403` restricciones, `429` anti-spam) y timeouts. |
| **`web_socket_channel`** | `^3.0.1` | Conexión bidireccional en vivo con `NotificationHub` y `ChatHub` para mensajes instantáneos, estado online y alertas. |
| **`flutter_map` + `latlong2` + `geolocator`** | `^8.3.0` / `^0.9.1` / `^14.0.2` | Mapas interactivos basados en OpenStreetMap y GPS del dispositivo para ubicar mascotas perdidas, avistamientos y configurar el radio de alertas cercanas. |
| **`firebase_core` + `firebase_messaging` + `awesome_notifications`** | `^4.9.0` / `^16.2.2` / `^0.11.0` | Recepción de push FCM en segundo plano/cerrado y renderizado de notificaciones locales ricas (con foto de la mascota, canales y navegación directa al reporte). |
| **`cloudinary_public` + `image_picker`** | `^0.23.1` / `^1.2.2` | Captura desde cámara/galería y subida directa a Cloudinary antes de enviar el reporte o avistamiento al API. |
| **`google_sign_in` + `flutter_facebook_auth`** | `^6.2.1` / `^7.1.1` | Autenticación social nativa en un toque para reducir fricción al reportar una mascota perdida. |
| **`home_widget` + `quick_actions`** | `^0.9.1` / `^1.1.0` | Widgets en la pantalla de inicio del teléfono y accesos rápidos al mantener presionado el ícono de la app (ej. reportar rápido). |
| **`shorebird_code_push`** | `^2.0.7` | **Actualizaciones OTA (Over-The-Air) de código Dart.** Permite publicar parches y mejoras sin esperar días de revisión en Play Store / App Store. |
| **`shared_preferences`** | `^2.2.2` | Persistencia local ligera de sesión (JWT, datos básicos de usuario, preferencias). |
| **`flutter_svg` + `gap` + `intl`** | `^2.0.10+1` / `^3.0.1` / `^0.20.2` | Íconos vectoriales nítidos, espaciado consistente con el design system (`HuellitasTokens`) y formato de fechas/horas locales. |

---

## 7. Frontends Web (`HuellitasNuxt/` y `PA/`)

### A. Web Pública (`HuellitasNuxt/` — Vue 3 + Nuxt)
- **Stack:** Vue 3, Nuxt (latest), TypeScript `5.9`, Sass, Leaflet `1.9.4`, `ubigeo-peru`.
- **Arquitectura:** Atomic Design (`atoms`, `molecules`, `organisms`) + composables reutilizables (`useAuth`, `usePets`, `useComments`, `useNotifications`, `useApi`).
- **¿Por qué Nuxt (SSR/Universal)?**
  1. **SEO y vistas previas al compartir:** Cuando alguien comparte el enlace de una mascota perdida en WhatsApp o Facebook, Nuxt permite renderizar metadatos en servidor para mostrar foto y descripción.
  2. **Rapidez de desarrollo y reactividad limpia** con Composition API y auto-imports.
  3. Incluye alertas flotantes geográficas en tiempo real (`LiveMapAlertOverlay`), mapa interactivo, chat en vivo, colecciones y comentarios anidados.

### B. Panel Administrativo (`PA/` — Angular 21)
- **Stack:** Angular `21.1` + Angular SSR (Express 5), **Signals**, RxJS, Leaflet `1.9.4`, `ngx-skeleton-loader`, Vitest `4`.
- **¿Por qué Angular para el Panel Admin?**
  1. Estructura estricta y modular ideal para un backoffice complejo con múltiples tablas, filtros, dashboards de impacto de rescate, gestión de roles/permisos granulares, denuncias, moderación y apelaciones de desbaneo.
  2. Interceptors HTTP nativos (`authInterceptor`, `urlInterceptor`) y Guards de rutas por permisos.

---

## 8. Seguridad, Funcionalidades Avanzadas y Calidad de Ingeniería (Puntos Fuertes para el Jurado)

1. **Sesiones persistentes seguras (Refresh Tokens con rotación):**
   - `POST /api/v1/auth/refresh` valida el hash SHA-256 en `refresh_tokens` (vigencia 30 días), invalida el token usado en cada renovación y revoca todas las sesiones si el usuario es baneado o cierra sesión.
2. **Control de acceso granular (RBAC + Restricciones temporales + Anti-IDOR):**
   - Roles con permisos por `vista:accion` + restricciones temporales independientes (`publicacion`, `comentario`, `chat`) + verificación en vivo de baneo en `JWTAuth` (`banCache` 15s).
   - Bloqueo de escalada de privilegios en registro público (`POST /api/v1/usuarios`), bloqueo de auto-verificación de DNI (`PUT /api/v1/usuarios/:id`), protección de propiedad en reportes y cierre de IDOR en avistamientos (`PUT /:id/estado`, `DELETE /:id`).
3. **Rate Limiting multicapa (`429 Too Many Requests`):**
   - Protección anti fuerza bruta en `/auth/login`, OAuth, `/auth/refresh`, registro y códigos OTP de 6 dígitos.
   - Anti-spam progresivo en 2 pasos (advertencia → bloqueo temporal de 10 min) para likes y mensajes.
4. **Geolocalización automática por IP y filtrado inteligente por ciudad:**
   - `GET /api/v1/location/ip` resuelve ciudad/departamento/coordenadas desde el backend (caché en memoria 30 min + fallback `ip-api.com` → `ipwho.is`), evitando bloqueos de CORS/adblockers en el navegador.
   - En `HuellitasNuxt`, `topbar__location` (`useSelectedLocation`) detecta la ubicación en la primera visita, respeta cambios manuales en `localStorage` y filtra reactivamente los reportes usando `fn_obtener_feed_mascotas` (insensible a tildes y mayúsculas).
5. **Comentarios recursivos y respuestas a respuestas optimizados:**
   - Árbol recursivo `WITH RECURSIVE` con protección contra ciclos, likes agregados en CTE sin subconsultas N+1, contadores incrementales $O(1)$, borrado lógico en cascada del subárbol y soporte completo de respuestas a respuestas en Web (`HuellitasNuxt`) y Móvil (`HuellitasMobil`) con indicador `Autor ▶ Destinatario`.
6. **Cierre de caso con historia de reencuentro y recordatorios automáticos:**
   - `POST /api/v1/reportes/:id/reunir` registra historia, foto opcional del reencuentro, si ayudó la app y notifica agradecimiento al usuario ayudante.
   - **Worker periódico (`ReporteRecordatorioWorker`):** corre cada 6 horas en Go, identifica reportes abiertos de 15 y 30 días con bloqueo optimista en BD (`recordatorio_nivel`) y envía notificación in-app/push (`RECORDATORIO_REPORTE`) + correo HTML vía Resend para evitar reportes "fantasma" en el mapa.
7. **Observabilidad (`GET /health`), Payloads Ligeros y Pruebas Automatizadas:**
   - `GET /health` y `GET /api/v1/health` verifican PostgreSQL + `HuellitasIA` con latencia en ms (`200 ok/degraded`, `503 error`), listo para healthchecks de Dokploy/Docker.
   - Proyecciones ligeras en `/perfil` (`?view=profile` para `UsuarioPerfilPublicoDTO` sin datos privados/moderación y `?view=feed` en publicaciones, likes y compartidos reduciendo ~65% el JSON).
   - Suite de **13 pruebas unitarias automatizadas** (`go test ./...`) cubriendo autenticación/refresh tokens, comentarios, control de acceso en avistamientos, cierre de reencuentros, worker de recordatorios y healthcheck.

---

## 9. Preguntas Frecuentes del Jurado (y cómo responderlas)

- **¿Por qué no hicieron todo en un solo lenguaje (ej. solo Node.js o solo Python)?**  
  *Respuesta:* Se aplicó arquitectura orientada al propósito de cada carga: **Go** para el backend concurrente (REST + WebSockets con bajo consumo de RAM), **Rust + ONNX** para inferencia de visión artificial de baja latencia sin sobrecarga de Python en producción, **Flutter** para experiencia móvil nativa multiplataforma, **Nuxt** para SEO/compartición web y **Angular** para un panel administrativo robusto.
- **¿Por qué las imágenes no pasan por el backend?**  
  *Respuesta:* Para evitar cuellos de botella de memoria y ancho de banda en el servidor API. La subida directa a Cloudinary descarga ese tráfico a un CDN especializado y el backend solo almacena y valida URLs.
- **¿Cómo garantizan que el sistema escale si hay miles de reportes y fotos?**  
  *Respuesta:* Paginación en todos los listados, índices parciales en PostgreSQL (comentarios, notificaciones, likes), índices vectoriales **HNSW** en `pgvector` para búsqueda visual en milisegundos, índices espaciales **PostGIS**, contadores cacheados $O(1)$ y tareas pesadas desacopladas en goroutines.
- **¿Qué pasa si un usuario móvil tiene la app cerrada y se pierde una mascota cerca?**  
  *Respuesta:* Si está conectado recibe la alerta al instante por WebSocket (`NotificationHub`); si tiene la app cerrada o en segundo plano, el backend dispara una notificación push multicast vía **Firebase Cloud Messaging (FCM)** usando las preferencias y radio geográfico del usuario.
