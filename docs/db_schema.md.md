# 🗄️ Diccionario de Datos: Huellitas Backend

Este documento describe la estructura completa de la base de datos de **Huellitas al Rescate**, organizada por módulos funcionales para facilitar su comprensión.

---
## 🏗️ Arquitectura General (Diagrama Entidad-Relación)

```mermaid
erDiagram
    %% Usuarios
    ROLES ||--o{ USUARIOS : "1 Rol agrupa Muchos Usuarios"
    USUARIOS ||--o{ AMISTAD : "1 Usuario tiene Muchas Amistades"
    USUARIOS ||--o{ USUARIO_BLOQUEADOS : "1 Usuario tiene Muchos Bloqueos"
    
    %% Reportes
    ESPECIES ||--o{ RAZAS : "1 Especie tiene Muchas Razas"
    ESPECIES ||--o{ REPORTE_MASCOTAS : "1 Especie agrupa Muchos Reportes"
    RAZAS ||--o{ REPORTE_MASCOTAS : "1 Raza agrupa Muchos Reportes"
    USUARIOS ||--o{ REPORTE_MASCOTAS : "1 Usuario publica Muchos Reportes"
    REPORTE_MASCOTAS ||--o{ IMAGEN_MASCOTA : "1 Reporte tiene Muchas Imágenes"
    REPORTE_MASCOTAS ||--o{ HISTORIAL_REPORTE_MASCOTA : "1 Reporte tiene Mucho Historial"
    REPORTE_MASCOTAS ||--o{ AVISTAMIENTOS : "1 Reporte tiene Muchos Avistamientos"
    USUARIOS ||--o{ AVISTAMIENTOS : "1 Usuario informa Muchos Avistamientos"
    AVISTAMIENTOS ||--o{ IMAGEN_AVISTAMIENTOS : "1 Avistamiento tiene Muchas Imágenes"
    
    %% Interacciones
    USUARIOS ||--o{ COMENTARIO_REPORTES : "1 Usuario escribe Muchos Comentarios"
    REPORTE_MASCOTAS ||--o{ COMENTARIO_REPORTES : "1 Reporte tiene Muchos Comentarios"
    COMENTARIO_REPORTES ||--o{ IMAGEN_COMENTARIOS : "1 Comentario tiene Muchas Imágenes"
    USUARIOS ||--o{ LIKE_REPORTES : "1 Usuario da Muchos Likes a Reportes"
    USUARIOS ||--o{ LIKE_COMENTARIOS : "1 Usuario da Muchos Likes a Comentarios"
    
    %% Chat
    USUARIOS ||--o{ CHATS : "1 Usuario participa en Muchos Chats"
    CHATS ||--o{ MENSAJES : "1 Chat contiene Muchos Mensajes"
    
    %% IA
    USUARIOS ||--|| LIMITE_COMPARACION_USUARIOS : "1 Usuario tiene 1 Límite de IA"
    USUARIOS ||--o{ INTENTO_COMPARACIONS : "1 Usuario realiza Muchos Intentos IA"
    INTENTO_COMPARACIONS ||--o{ COINCIDENCIA_COMPARACIONS : "1 Intento devuelve Muchas Coincidencias"
    
    %% Moderación
    USUARIOS ||--o{ DENUNCIA : "1 Usuario hace Muchas Denuncias"
    USUARIOS ||--o{ REGISTRO_MODERACIONS : "1 Moderador ejecuta Muchas Moderaciones"
    USUARIOS ||--o{ SOLICITUD_DESBANEOS : "1 Usuario envía Muchas Solicitudes de Desbaneo"

    %% Organizaciones Aliadas y Eventos
    USUARIOS ||--o{ ORGANIZACIONES : "1 Usuario solicita/crea Organizaciones"
    ORGANIZACIONES ||--o{ ORGANIZACION_MIEMBROS : "1 Organización tiene Muchos Administradores"
    USUARIOS ||--o{ ORGANIZACION_MIEMBROS : "1 Usuario administra Varias Organizaciones"
    ORGANIZACIONES ||--o{ ORGANIZACION_INVITACIONES : "1 Organización envía Muchas Invitaciones"
    USUARIOS ||--o{ ORGANIZACION_INVITACIONES : "1 Usuario recibe Invitaciones de Equipo"
    ORGANIZACIONES ||--o{ EVENTOS_ORGANIZACION : "1 Organización publica Muchos Eventos"
    ORGANIZACIONES ||--o{ REPORTE_MASCOTAS : "1 Organización publica Adopciones y Reportes"
    EVENTOS_ORGANIZACION ||--o{ HISTORIAL_EVENTOS_ORGANIZACION : "1 Evento registra Mucho Historial"
```

---

## 🛡️ 1. Módulo de Usuarios y Seguridad

Gestiona la autenticación, roles, perfil público y relaciones entre los usuarios.

### `roles`
Define los roles del sistema y sus permisos base.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_role | uuid | PK | ID único del rol |
| nombre | text | NOT NULL, UNIQUE | Nombre del rol |
| slug | text | NOT NULL, UNIQUE | admin, moderator, user etc. |
| descripcion | text | NULL | Descripción del rol |
| permisos | jsonb | DEFAULT '[]' | Lista de permisos |
| color | varchar(20) | DEFAULT '#6366f1' | Color del rol |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `usuarios`
Tabla principal de autenticación y perfil de usuario.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | uuid | PK, DEFAULT | ID único generado (UUID v4) |
| nombre | text | NOT NULL | Nombre completo del usuario |
| email | text | NOT NULL, UNIQUE | Email único para login |
| telefono | text | NOT NULL | Teléfono de contacto |
| password | text | NULL | Hash bcrypt |
| departamento | text | DEFAULT '' | Departamento |
| ciudad | text | DEFAULT '' | Ciudad |
| provincia | text | DEFAULT '' | Provincia |
| distrito | text | DEFAULT '' | Distrito del usuario |
| foto_perfil | text | NULL | URL de foto de perfil |
| foto_portada | text | NULL | URL de imagen de portada del perfil |
| bio | text | NULL | Descripción del usuario |
| dni_verificado | boolean | DEFAULT false | Si verificó su identidad |
| is_verificado | boolean | DEFAULT false | Si el usuario está verificado por el sistema |
| id_role | uuid | NULL, FK → roles | ID del rol asignado |
| permisos | jsonb | DEFAULT '[]' | Permisos específicos del usuario |
| esta_baneado | boolean | DEFAULT false | Si está baneado del sistema |
| baneado_hasta | timestamp | NULL | Fecha límite del baneo |
| restricciones | jsonb | DEFAULT '{}' | Restricciones temporales por tipo (`publicacion`, `comentario`, `chat`) |
| ultimo_login | timestamp | NULL | Último inicio de sesión |
| ultimo_ping | timestamp | NULL | Último ping online |
| ubicacion | geography | NULL | Coordenadas GPS del usuario |
| radio | numeric | NULL | Radio de alcance (metros) |
| preferencias_notificacion | jsonb | NOT NULL, DEFAULT '{}' | Preferencias de notificaciones y filtros del mapa de cobertura (`alertas_cercanas`, `avistamientos`, `mensajes`, `menciones`, `comentarios`, `likes`, `estados_reporte`, `especies_ids`) |
| recovery_code | varchar(6) | NULL | Código de recuperación |
| recovery_expires | timestamp | NULL | Expiración del código |
| fcm_token | text | NULL | Token de Firebase Cloud Messaging para push notifications |
| ultimo_cambio_nombre | timestamp | NULL | Última fecha en que cambió su nombre de usuario |
| creado_en | timestamp | NULL | Fecha y hora de creación |
| actualizado_en | timestamp | NULL | Fecha y hora de última actualización |

### `amistads`
Gestión de amistades entre usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_amistad | uuid | PK | ID único de amistad |
| id_solicitante | uuid | FK → usuarios, NOT NULL | Usuario solicitante |
| id_receptor | uuid | FK → usuarios, NOT NULL | Usuario receptor |
| estado | text | DEFAULT 'pendiente' | pendiente, aceptada, rechazada |
| creado_en | timestamp | AUTO | Fecha y hora |
| actualizado_en | timestamp | AUTO | Fecha y hora |

### `usuario_bloqueados`
Gestión de usuarios bloqueados de forma personal por otros usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario_bloqueado | uuid | PK | ID generado por PostgreSQL |
| id_usuario_que_bloquea | uuid | FK → usuarios, NOT NULL | Usuario que realiza el bloqueo |
| id_usuario_que_es_bloqueado | uuid | FK → usuarios, NOT NULL | Usuario que es bloqueado |
| razon | text | NULL | Motivo del bloqueo |
| dias_baneado | bigint | NULL | Días que aplica el bloqueo |
| creado_en | timestamp | AUTO | Fecha y hora del bloqueo |

### `codigos_registro`
Códigos temporales enviados por correo electrónico para verificar el registro de nuevos usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| email | varchar(255) | PK | Correo destinatario |
| codigo | varchar(6) | NOT NULL | Código numérico de verificación |
| expira_en | timestamp | NOT NULL | Expiración del código |
| creado_en | timestamp | AUTO | Fecha de generación |

### `refresh_tokens`
Tokens de renovación persistentes (30 días, hash SHA-256) para sesiones continuas con rotación automática.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_refresh_token | uuid | PK, DEFAULT | ID único del token |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario propietario |
| token_hash | varchar(64) | NOT NULL, UNIQUE | Hash SHA-256 del token opaco |
| expira_en | timestamp | NOT NULL | Fecha de expiración (30 días) |
| revocado | boolean | NOT NULL, DEFAULT false | Si fue rotado o revocado en logout/baneo |
| creado_en | timestamp | AUTO | Fecha de emisión |

---

## 🐾 2. Módulo de Mascotas y Reportes

Eje central de la aplicación. Contiene la información de las mascotas y sus categorías.

### `especies`
Define los tipos generales de animales soportados.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_especie | uuid | PK | ID único generado (UUID v4) |
| nombre | text | NOT NULL, UNIQUE | Perro, Gato, Ave, etc. |
| icono_url | text | NULL | URL del ícono/ilustración SVG o PNG de la especie |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `razas`
Lista de razas específicas vinculadas a una especie.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_raza | uuid | PK | ID único generado (UUID v4) |
| id_especie | uuid | FK → especies, NOT NULL | Especie a la que pertenece |
| nombre | text | NOT NULL | Pitbull, Siamés, etc. |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `colores`
Catálogo de colores disponibles para asignar a las características físicas de las mascotas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_color | uuid | PK | ID único del color |
| nombre | varchar(50) | NOT NULL, UNIQUE | Nombre del color (ej. Negro, Blanco) |
| hex | varchar(7) | NOT NULL | Valor hexadecimal del color (ej. #000000) |
| creado_en | timestamp | AUTO | Fecha de registro |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `tamanios`
Catálogo maestro de tamaños de mascotas (Mini / Toy, Pequeño, Mediano, Grande, Gigante).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_tamanio | uuid | PK | ID único del tamaño |
| nombre | varchar(100) | NOT NULL, UNIQUE | Nombre del tamaño |
| slug | varchar(50) | NOT NULL, UNIQUE | Identificador slug (`toy`, `pequeno`, `mediano`, `grande`, `gigante`) |
| descripcion | text | NULL | Descripción de referencia en kg |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `pelajes`
Catálogo maestro de tipos de pelaje (Sin pelo, Corto, Semilargo, Largo, Duro / Alambre, Rizado).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_pelaje | uuid | PK | ID único del pelaje |
| nombre | varchar(100) | NOT NULL, UNIQUE | Nombre del pelaje |
| slug | varchar(50) | NOT NULL, UNIQUE | Identificador slug (`sin_pelo`, `corto`, `semilargo`, `largo`, `duro`, `rizado`) |
| descripcion | text | NULL | Descripción del tipo de pelaje |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

### `reporte_mascotas`
Reportes de mascotas perdidas, encontradas o avistadas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_reporte_mascota | uuid | PK, DEFAULT | ID único generado (`gen_random_uuid()`) |
| id_usuario | uuid | FK → usuarios, NOT NULL | Autor del reporte |
| id_especie | uuid | FK → especies, NOT NULL | Tipo de mascota |
| id_raza | uuid | FK → razas, NOT NULL | Raza de la mascota |
| id_tamanio | uuid | FK → tamanios, NULL | Tamaño de la mascota |
| id_pelaje | uuid | FK → pelajes, NULL | Pelaje de la mascota |
| nombre | text | NULL | Nombre de la mascota |
| caracteristicas | jsonb | NOT NULL | Datos físicos y adicionales (sexo, tamanio, color, pelo, etc.). Campo opcional `condicion_encontrado` (string, solo aplica si `estado = 1` / encontrado): `deambulando`, `abandonado`, `en_riesgo`, `no_identificado`, `fallecido` |
| descripcion | text | NULL | Descripción detallada |
| estado | bigint | DEFAULT 2 | 1=encontrado, 2=perdido, 3=avistado, 4=reunido, 5=adopcion |
| latitud | numeric | NULL | Coordenada de latitud |
| longitud | numeric | NULL | Coordenada de longitud |
| radio | numeric | NULL | Radio de búsqueda/avistamiento |
| fecha_avistamiento | text | NULL | Fecha del suceso |
| hora_avistamiento | text | NULL | Hora del suceso |
| esta_archivado | boolean | DEFAULT false | Si fue archivado |
| creado_en | timestamp | NULL | Fecha y hora de creación |
| actualizado_en | timestamp | NULL | Fecha y hora de última actualización |
| ubicacion | geography | NULL | Ubicación geoespacial PostGIS (Point, 4326) |
| departamento | text | DEFAULT '' | Departamento |
| provincia | text | DEFAULT '' | Provincia |
| distrito | text | DEFAULT '' | Distrito del reporte |
| direccion | text | NULL | Texto legible de la dirección geocodificada |
| total_comentarios | bigint | DEFAULT 0 | Total de comentarios (cache) |
| total_likes | bigint | DEFAULT 0 | Total de likes (cache) |
| total_vistas | bigint | DEFAULT 0 | Total acumulado de vistas |
| id_chat | uuid | NULL, FK → chats | Chat asociado |
| collar | boolean | DEFAULT false | Indica si lleva collar |
| collar_color | text | NULL | Color del collar |
| recompensa | boolean | DEFAULT false | Indica si ofrece recompensa |
| monto_recompensa | numeric | DEFAULT 0 | Monto de la recompensa |
| eliminado | int | DEFAULT 0 | Soft delete (`0` activo, `1` eliminado) |
| recordatorio_nivel | int | NOT NULL, DEFAULT 0 | Nivel de recordatorio automático enviado (`0`=ninguno, `1`=15 días, `2`=30 días) |
| ultimo_recordatorio_en | timestamp | NULL | Fecha del último recordatorio automático enviado |
| historia_reencuentro | text | DEFAULT '' | Relato opcional del cierre de caso / reencuentro |
| foto_reencuentro | text | DEFAULT '' | URL de la foto opcional del reencuentro |
| reunido_en | timestamp | NULL | Fecha y hora en que se marcó como reunido |
| reunido_con_ayuda_app | boolean | NOT NULL, DEFAULT false | Indica si la app/comunidad ayudó en el reencuentro |
| id_usuario_ayudante | uuid | FK → usuarios, NULL | Usuario de la comunidad que ayudó a encontrarla |
| id_avistamiento_clave | uuid | FK → avistamientos, NULL | Avistamiento clave que llevó al reencuentro |
| id_organizacion | uuid | FK → organizaciones (SET NULL), NULL | Organización aliada a cuyo nombre se publicó el reporte o adopción (`X-Organization-ID`) |

### `reporte_vistas_diarias`
Agregación diaria de vistas por reporte para métricas sin sobrecarga.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_reporte_mascota | uuid | PK, FK → reporte_mascotas | Reporte visualizado |
| fecha | date | PK, DEFAULT CURRENT_DATE | Día de la métrica |
| total_vistas | bigint | NOT NULL, DEFAULT 1 | Cantidad de vistas en esa fecha |

### `imagen_mascota`
Fotos asociadas a un reporte.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_imagen_mascota | uuid | PK | ID único generado (UUID v4) |
| id_reporte_mascota | uuid | FK → reporte_mascotas, NOT NULL | Reporte al que pertenece |
| url | text | NOT NULL | URL de la imagen almacenada |
| es_principal | boolean | DEFAULT false | Si es la foto principal del reporte |
| embedding | vector | | Vector generado por IA para comparación |
| embedding_modelo | text | | Versión del modelo usado |
| creado_en | timestamp | AUTO | Fecha y hora de subida |

### `historial_reporte_mascota`
Auditoría de cambios en los reportes (Snapshots).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_historial_reporte | uuid | PK | ID generado por PostgreSQL |
| id_reporte_mascota | uuid | FK → reporte_mascotas, NOT NULL | Reporte modificado |
| id_usuario | uuid | FK → usuarios, NOT NULL | Quién hizo el cambio |
| snapshot | jsonb | | Snapshot completo de la entidad antes del cambio |
| cambios | jsonb | | Diferencia exacta en JSON |
| modificado_en | timestamp | AUTO | Fecha y hora del cambio |

### `avistamientos`
Reporte de avistamientos realizados por usuarios para ayudar a encontrar una mascota.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_avistamiento | uuid | PK, DEFAULT | ID único del avistamiento |
| id_reporte_mascota | uuid | FK → reporte_mascotas, NOT NULL | ID del reporte de mascota asociado |
| id_usuario_informante | uuid | FK → usuarios, NOT NULL | ID del usuario que reportó el avistamiento |
| latitud | numeric | NULL | Latitud geográfica del avistamiento |
| longitud | numeric | NULL | Longitud geográfica del avistamiento |
| radio | numeric | NULL | Radio de incertidumbre (metros) |
| fecha_avistamiento | text | NULL | Fecha en la que ocurrió el avistamiento |
| hora_avistamiento | text | NULL | Hora aproximada del avistamiento |
| ubicacion | text | NULL | Dirección de referencia o texto del lugar |
| descripcion | text | NULL | Detalles adicionales del avistamiento |
| estado | bigint | DEFAULT 2 | Estado del avistamiento: 1=aceptado, 2=pendiente, 3=rechazado |
| creado_en | timestamp | AUTO | Fecha y hora de creación |
| actualizado_en | timestamp | AUTO | Fecha y hora de última actualización |

### `imagen_avistamientos`
Fotos adjuntadas por los informantes como prueba de un avistamiento.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_imagen_avistamiento | uuid | PK, DEFAULT | ID único de la imagen del avistamiento |
| id_avistamiento | uuid | FK → avistamientos, NOT NULL | ID del avistamiento asociado |
| url | text | NOT NULL | URL de la imagen del avistamiento |
| creado_en | timestamp | AUTO | Fecha y hora de creación |

### `compartido_reportes`
Registra cuando un usuario comparte una publicación (repost) de mascota en su propio feed.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_compartido | uuid | PK | ID único del repost |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario que comparte |
| id_reporte_mascota | uuid | FK → reporte_mascotas, NOT NULL | Reporte compartido |
| creado_en | timestamp | AUTO | Fecha de compartición |

---

## 💬 3. Módulo de Interacciones

Manejo de la comunicación pública y validación social (likes, comentarios).

### `comentario_reportes`
Comentarios en los reportes de mascotas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_comentario | uuid | PK | ID único generado (UUID v4) |
| id_usuario | uuid | FK → usuarios, NOT NULL | Autor del comentario |
| id_reporte_mascota | uuid | FK → reporte_mascotas, NOT NULL | Reporte comentado |
| id_comentario_padre | uuid | FK → comentario_reportes, NULL | Comentario al que responde |
| contenido | text | NOT NULL | Texto del comentario |
| esta_eliminado | boolean | DEFAULT false | Soft delete |
| creado_en | timestamp | AUTO | Fecha y hora de creación |
| actualizado_en | timestamp | AUTO | Fecha y hora de última edición |

### `imagen_comentarios`
Imágenes que se adjuntan a comentarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_imagen_comentario | uuid | PK | ID único generado (UUID v4) |
| id_comentario | uuid | FK → comentario_reportes, NOT NULL | Comentario al que pertenece |
| url | text | NOT NULL | URL de la imagen |
| creado_en | timestamp | AUTO | Fecha de subida |

### `like_reportes`
Likes otorgados a reportes.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | uuid | PK, FK → usuarios | Usuario que dio like |
| id_reporte_mascota | uuid | PK, FK → reporte_mascotas | Reporte que recibió like |
| creado_en | timestamp | AUTO | Fecha del like |

### `like_comentarios`
Likes otorgados a comentarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | uuid | PK, FK → usuarios | Usuario que dio like |
| id_comentario | uuid | PK, FK → comentario_reportes | Comentario que recibió like |
| creado_en | timestamp | AUTO | Fecha del like |

### `colecciones`
Colecciones personalizadas creadas por los usuarios para organizar sus reportes guardados (ej. "Bonitos", "Por buscar", etc.).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_coleccion | uuid | PK | ID único generado (UUID v4) |
| id_usuario | uuid | FK → usuarios, NOT NULL, UNIQUE(id_usuario, nombre) | Usuario propietario de la colección |
| nombre | varchar(100) | NOT NULL, UNIQUE(id_usuario, nombre) | Nombre de la colección |
| descripcion | text | NULL | Descripción opcional |
| es_privada | boolean | DEFAULT true | Indica si la colección es privada |
| creado_en | timestamp | AUTO | Fecha de creación |
| actualizado_en | timestamp | AUTO | Fecha de última actualización |

### `guardado_reportes`
Almacena los reportes marcados como favoritos o guardados por los usuarios (bookmarks), opcionalmente asociados a una colección.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | uuid | PK, FK → usuarios | Usuario que guarda el reporte |
| id_reporte_mascota | uuid | PK, FK → reporte_mascotas | Reporte guardado |
| id_coleccion | uuid | FK → colecciones, NULL, ON DELETE SET NULL | Colección opcional a la que pertenece el guardado |
| creado_en | timestamp | AUTO | Fecha de guardado |

---

## ✉️ 4. Módulo de Chat Privado

Conversaciones privadas (1-1) y mensajes directos.

### `chats`
Salas de chat.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_chat | uuid | PK | ID único generado (UUID v4) |
| id_usuario_uno | uuid | FK → usuarios, NOT NULL | Primer participante |
| id_usuario_dos | uuid | FK → usuarios, NOT NULL | Segundo participante |
| oculto_por_uno | boolean | DEFAULT false | Ocultar chat para el usuario 1 |
| oculto_por_dos | boolean | DEFAULT false | Ocultar chat para el usuario 2 |
| creado_en | timestamp | AUTO | Fecha de creación del chat |

### `mensajes`
Mensajes individuales dentro de un chat.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_mensaje | uuid | PK | ID único generado (UUID v4) |
| id_chat | uuid | FK → chats, NOT NULL | Chat al que pertenece |
| id_remitente | uuid | FK → usuarios, NOT NULL | Usuario que envió el mensaje |
| contenido | text | NOT NULL | Texto del mensaje |
| tipo | text | DEFAULT 'texto' | 'texto', 'imagen', 'avistamiento' |
| id_reporte_mascota | uuid | NULL | Reporte anclado opcional |
| leido | boolean | DEFAULT false | Si fue leído |
| creado_en | timestamp | AUTO | Fecha de envío |

---

## 🤖 5. Módulo de Inteligencia Artificial

Uso de modelos vectoriales (pgvector) para buscar mascotas perdidas a partir de fotografías.

### `intento_comparacions`
Registro de la imagen subida para iniciar la búsqueda.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_intento_comparacion | uuid | PK | ID único generado (UUID v4) |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario que realizó la búsqueda |
| imagen_subida | varchar | NOT NULL | URL de la imagen subida para comparar |
| estado | varchar | DEFAULT 'pendiente' | pendiente, procesando, completado, fallido |
| creado_en | timestamp | AUTO | Fecha del intento |

### `coincidencia_comparacions`
Mascotas devueltas como "Match" a partir de un intento de comparación.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_coincidencia | uuid | PK | ID único generado (UUID v4) |
| id_intento | uuid | FK → intento_comparacions, NOT NULL | Intento origen |
| id_reporte_mascota_coincidente | uuid | FK → reporte_mascotas, NOT NULL | Reporte que coincide |
| puntaje_similitud | float | | Nivel de confianza de la IA |
| revisado_por_usuario | boolean | DEFAULT false | Si el usuario ya lo revisó |
| creado_en | timestamp | AUTO | Fecha del match |

### `limite_comparacion_usuarios`
Control de cuota para realizar búsquedas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_limite_comparacion | uuid | PK | ID generado por PostgreSQL |
| id_usuario | uuid | FK → usuarios, UNIQUE, NOT NULL | Usuario de la cuota |
| intentos_usados | int | DEFAULT 0 | Cuántos intentos usó |
| intentos_maximos | int | DEFAULT 3 | Límite permitido |
| actualizado_en | timestamp | AUTO | Fecha de actualización |

---

## ⚖️ 6. Módulo de Moderación y Sistema

Control, penalizaciones y notificaciones de todo el sistema.

### `denuncia`
Reportes sobre comportamiento o contenido inapropiado.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_denuncia | uuid | PK | ID único generado (UUID v4) |
| id_denunciante | uuid | FK → usuarios, NOT NULL | Denunciante |
| tipo_objetivo | text | NOT NULL | reporte, comentario, perfil |
| id_objetivo | uuid | NOT NULL | ID del objeto denunciado |
| motivo | text | NOT NULL | spam, acoso, etc. |
| descripcion | text | NULL | Detalles |
| estado | text | DEFAULT 'pendiente' | pendiente, revisada, descartada |
| revisado_en | timestamp | NULL | Fecha de revisión |
| creado_en | timestamp | AUTO | Fecha de creación |

### `registro_moderacions`
Auditoría de acciones realizadas por el Staff (bans, deletes).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_moderacion | uuid | PK | ID generado por PostgreSQL |
| id_usuario_moderador | uuid | FK → usuarios, NOT NULL | Staff |
| accion | text | NOT NULL | eliminar_publicacion, banear_usuario |
| tipo_objetivo | text | NOT NULL | reporte, comentario, usuario |
| id_objetivo | uuid | NOT NULL | ID del objeto moderado |
| razon | text | NOT NULL | Justificación |
| dias_baneado | bigint | NULL | Días aplicados |
| tipo_restriccion | text | NULL | Tipo de restricción (chat, publicacion, etc) |
| revertido | boolean | DEFAULT false | Si fue anulado |
| id_usuario_revertidor | uuid | FK → usuarios, NULL | Admin que anuló |
| revertido_en | timestamp | NULL | Fecha de anulación |
| creado_en | timestamp | AUTO | Fecha de acción |

### `solicitud_desbaneos`
Apelaciones de los usuarios para levantar sanciones.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_solicitud_desbaneo | uuid | PK | ID de PostgreSQL |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario baneado |
| mensaje | text | NOT NULL | Apelación |
| imagenes | text[] | NULL | Evidencias en imágenes |
| estado | text | DEFAULT 'pendiente' | pendiente, aceptado, rechazado |
| respuesta | text | NULL | Respuesta del staff |
| id_usuario_moderador | uuid | FK → usuarios, NULL | Moderador a cargo |
| revisado_en | timestamp | NULL | Fecha de revisión |
| creado_en | timestamp | AUTO | Fecha de apelación |

### `notificacions`
Registro de notificaciones enviadas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_notificacion | uuid | PK | ID único generado (UUID v4) |
| id_usuario | uuid | FK → usuarios, NOT NULL | Receptor |
| id_actor | uuid | FK → usuarios, NULL | Emisor (opcional) |
| tipo | text | NOT NULL | LIKE, COMENTARIO, MATCH_IA, RECORDATORIO_REPORTE, ORGANIZACION, ORGANIZACION_INVITACION |
| mensaje | text | NOT NULL | Texto de la alerta |
| entidad_tipo | text | NULL | REPORTE, USUARIO, ORGANIZACION, ORGANIZACION_INVITACION, etc |
| id_entidad | uuid | NULL | ID de entidad para enlace rápido |
| leido | boolean | DEFAULT false | Estado de lectura |
| leido_en | timestamp | NULL | Fecha de lectura |
| esta_eliminado | boolean | DEFAULT false | Soft delete en la bandeja del usuario |
| creado_en | timestamp | AUTO | Fecha de creación |

### `registro_usos`
Analíticas internas de sistema.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_registro_uso | uuid | PK | ID generado por PostgreSQL |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario activo |
| accion | varchar | NOT NULL | comparar, publicar, etc |
| entidad_tipo | varchar | | Tipo de entidad tocada |
| id_entidad | uuid | | ID de la entidad |
| ip | varchar | | IP de origen |
| metadata | jsonb | DEFAULT '{}' | Metadatos adicionales del evento |
| creado_en | timestamp | AUTO | Fecha de la acción |

---

## 🏥 7. Módulo de Organizaciones Aliadas y Eventos

Gestiona páginas institucionales separadas del perfil personal (veterinarias, albergues y colectivos rescatistas), su equipo de administradores y sus campañas/eventos solidarios.

### `organizaciones`
Entidad principal de aliados. Nace en estado `pendiente` desde `/aliados/unirse` y, tras la aprobación del staff, queda pública (`estado = 'aprobado'`, `verificada = true`) sin duplicar tablas.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_organizacion | uuid | PK, DEFAULT gen_random_uuid() | ID único de la organización |
| id_usuario_creador | uuid | FK → usuarios, NOT NULL | Usuario que solicitó/creó la organización |
| tipo | varchar(20) | NOT NULL | `veterinaria`, `albergue` o `rescatista` |
| nombre | varchar(150) | NOT NULL | Nombre comercial o del albergue |
| slug | varchar(160) | UNIQUE, NOT NULL | Identificador amigable para URL pública |
| descripcion | text | NOT NULL, DEFAULT '' | Descripción de la labor de la organización |
| logo_url | text | NOT NULL, DEFAULT '' | URL del logo en Cloudinary |
| portada_url | text | NOT NULL, DEFAULT '' | URL de portada en Cloudinary |
| ruc | varchar(20) | NOT NULL, DEFAULT '' | RUC o registro opcional para verificación |
| whatsapp | varchar(30) | NOT NULL, DEFAULT '' | Teléfono o WhatsApp de contacto |
| email_contacto | varchar(150) | NOT NULL, DEFAULT '' | Correo de contacto institucional |
| red_social_url | text | NOT NULL, DEFAULT '' | Enlace a Facebook, Instagram o sitio web |
| actividades | jsonb | NOT NULL, DEFAULT '[]' | Actividades declaradas (esterilización, eventos caritativos, adopciones, etc.) |
| horarios | jsonb | NOT NULL, DEFAULT '{}' | Horarios de atención estructurados |
| departamento | varchar(100) | NOT NULL, DEFAULT '' | Departamento |
| provincia | varchar(100) | NOT NULL, DEFAULT '' | Provincia |
| distrito | varchar(100) | NOT NULL, DEFAULT '' | Distrito |
| ubicacion_texto | varchar(200) | NOT NULL, DEFAULT '' | Ciudad / distrito visible en tarjeta |
| direccion | varchar(250) | NOT NULL, DEFAULT '' | Dirección física de atención |
| latitud | numeric | NULL | Latitud decimal |
| longitud | numeric | NULL | Longitud decimal |
| ubicacion | geography(Point, 4326) | NULL | Punto PostGIS para búsquedas en mapa |
| estado | varchar(20) | NOT NULL, DEFAULT 'pendiente' | `pendiente`, `aprobado`, `rechazado`, `suspendido` |
| verificada | boolean | NOT NULL, DEFAULT false | Badge de organización verificada |
| motivo_rechazo | text | NOT NULL, DEFAULT '' | Razón en caso de rechazo o suspensión |
| revisado_por | uuid | FK → usuarios, NULL | Moderador/admin que revisó la solicitud |
| revisado_en | timestamptz | NULL | Fecha de revisión |
| creado_en | timestamptz | NOT NULL, DEFAULT now() | Fecha de creación |
| actualizado_en | timestamptz | NOT NULL, DEFAULT now() | Fecha de última actualización |
| eliminado | integer | NOT NULL, DEFAULT 0 | Soft delete (`0` activo, `1` eliminado) |

### `organizacion_miembros`
Relación N:M entre `organizaciones` y `usuarios` para administración estilo Páginas de Facebook (múltiples responsables por veterinaria o albergue).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_organizacion | uuid | PK, FK → organizaciones (CASCADE) | ID de la organización |
| id_usuario | uuid | PK, FK → usuarios (CASCADE) | ID del usuario miembro |
| rol | varchar(20) | NOT NULL, DEFAULT 'editor' | `owner`, `admin` o `editor` |
| creado_en | timestamptz | NOT NULL, DEFAULT now() | Fecha de incorporación |

### `organizacion_invitaciones`
Invitaciones con flujo de aceptación explícita para incorporar `admin` o `editor` al equipo de una organización aprobada. Emite notificación `ORGANIZACION_INVITACION` en tiempo real al destinatario y garantiza como máximo 1 invitación `pendiente` simultánea por `(id_organizacion, id_usuario)` mediante el índice único parcial `ux_org_invitaciones_pendiente`.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_invitacion | uuid | PK, DEFAULT gen_random_uuid() | ID único de la invitación |
| id_organizacion | uuid | FK → organizaciones (CASCADE), NOT NULL | Organización que invita |
| id_usuario | uuid | FK → usuarios (CASCADE), NOT NULL | Usuario invitado |
| invitado_por | uuid | FK → usuarios (CASCADE), NOT NULL | Miembro (`owner`/`admin`) que envió la invitación |
| rol | varchar(20) | NOT NULL, DEFAULT 'editor' | Rol propuesto: `admin` (solo `owner`) o `editor` |
| estado | varchar(20) | NOT NULL, DEFAULT 'pendiente' | `pendiente`, `aceptada`, `rechazada` o `cancelada` |
| creado_en | timestamptz | NOT NULL, DEFAULT now() | Fecha de envío |
| respondido_en | timestamptz | NULL | Fecha de aceptación, rechazo o cancelación |

### `eventos_organizacion`
Campañas de esterilización, vacunación, eventos caritativos y jornadas de adopción publicadas por organizaciones aprobadas (Fase 2).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_evento | uuid | PK, DEFAULT gen_random_uuid() | ID único del evento |
| id_organizacion | uuid | FK → organizaciones (CASCADE), NOT NULL | Organización organizadora |
| id_usuario_autor | uuid | FK → usuarios, NOT NULL | Miembro que publicó el evento |
| tipo | varchar(30) | NOT NULL | `esterilizacion`, `vacunacion`, `caritativo`, `adopcion`, `otro` |
| titulo | varchar(160) | NOT NULL | Título del evento o campaña |
| descripcion | text | NOT NULL, DEFAULT '' | Detalles del evento |
| imagen_url | text | NOT NULL, DEFAULT '' | Afiche o foto principal |
| fecha_inicio | timestamptz | NOT NULL | Fecha y hora de inicio |
| fecha_fin | timestamptz | NULL | Fecha y hora de cierre |
| es_gratuito | boolean | NOT NULL, DEFAULT true | Si la actividad es gratuita |
| costo_referencial | numeric | NOT NULL, DEFAULT 0 | Costo solidario o referencial |
| cupos_totales | integer | NULL | Límite de cupos si aplica |
| url_inscripcion | text | NOT NULL, DEFAULT '' | Enlace externo de registro |
| whatsapp_info | varchar(30) | NOT NULL, DEFAULT '' | WhatsApp de consultas |
| direccion | varchar(250) | NOT NULL, DEFAULT '' | Dirección del evento |
| departamento | varchar(100) | NOT NULL, DEFAULT '' | Departamento |
| distrito | varchar(100) | NOT NULL, DEFAULT '' | Distrito |
| latitud | numeric | NULL | Latitud |
| longitud | numeric | NULL | Longitud |
| ubicacion | geography(Point, 4326) | NULL | Coordenada PostGIS para el mapa |
| estado | varchar(20) | NOT NULL, DEFAULT 'publicado' | `borrador`, `publicado`, `finalizado`, `cancelado` |
| editado_en | timestamptz | NULL | Última fecha de edición de contenido (habilita el badge público *Editado*) |
| creado_en | timestamptz | NOT NULL, DEFAULT now() | Fecha de creación |
| actualizado_en | timestamptz | NOT NULL, DEFAULT now() | Última actualización |
| eliminado | integer | NOT NULL, DEFAULT 0 | Soft delete (`0` activo, `1` eliminado) |

### `historial_eventos_organizacion`
Registro inmutable de auditoría campo por campo (`diff` `{ campo: { anterior, nuevo } }`) para transparencia pública y respaldo ante cambios de última hora (precio, fecha, ubicación o cancelación).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_historial_evento | uuid | PK, DEFAULT gen_random_uuid() | ID único del registro de historial |
| id_evento | uuid | FK → eventos_organizacion (CASCADE), NOT NULL | Evento auditado |
| id_usuario | uuid | FK → usuarios, NOT NULL | Usuario responsable del cambio (solo visible a miembros y staff) |
| origen | varchar(20) | NOT NULL, DEFAULT 'organizacion' | `organizacion` o `moderacion` |
| accion | varchar(20) | NOT NULL | `creado`, `editado`, `estado` o `eliminado` |
| cambios | jsonb | NOT NULL, DEFAULT '{}' | Mapa de cambios `{ campo: { anterior, nuevo } }` |
| creado_en | timestamptz | NOT NULL, DEFAULT now() | Marca temporal exacta del cambio |
