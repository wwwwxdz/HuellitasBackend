# Huellitas al Rescate - Documentación de Base de Datos

## Índice
1. [Diagrama de Relaciones](#diagrama-de-relaciones)
2. [Tablas Principales](#tablas-principales)
   - [usuarios](#usuarios)
   - [reporte_mascotas](#reporte_mascotas)
   - [imagen_mascotas](#imagen_mascotas)
3. [Sistema de Comentarios y Likes](#sistema-de-comentarios-y-likes)
   - [comentario_reportes](#comentario_reportes)
   - [imagen_comentarios](#imagen_comentarios)
   - [like_reportes](#like_reportes)
4. [Sistema de Chat](#sistema-de-chat)
   - [chats](#chats)
   - [mensajes](#mensajes)
5. [Sistema de Comparación IA](#sistema-de-comparación-ia)
   - [intento_comparacions](#intento_comparacions)
   - [coincidencia_comparacions](#coincidencia_comparacions)
   - [limite_comparacion_usuarios](#limite_comparacion_usuarios)
6. [Sistema de Moderación](#sistema-de-moderación)
   - [registro_moderacions](#registro_moderacions)
   - [solicitud_desbaneos](#solicitud_desbaneos)
   - [usuario_bloqueados](#usuario_bloqueados)
   - [denuncias](#denuncias)
7. [Auditoría y Logs](#auditoría-y-logs)
   - [historial_reporte_mascotas](#historial_reporte_mascotas)
   - [registro_usos](#registro_usos)
   - [notificacions](#notificacions)

---

## Diagrama de Relaciones

```
usuarios (1) ──┬─── (N) reporte_mascotas
               │         │
               │         ├─── (N) imagen_mascotas
               │         ├─── (N) comentario_reportes
               │         ├─── (N) like_reportes
               │         ├─── (N) historial_reporte_mascotas
               │         └─── (1) chats [opcional]
               │
               ├─── (N) comentario_reportes
               ├─── (N) like_reportes
               ├─── (N) intento_comparacions
               ├─── (1) limite_comparacion_usuarios
               ├─── (N) notificacions
               ├─── (N) registro_usos
               ├─── (N) registro_moderacions
               ├─── (N) solicitud_desbaneos
               ├─── (N) usuario_bloqueados [como bloqueador]
               ├─── (N) usuario_bloqueados [como bloqueado]
               ├─── (N) chats [como usuario_uno]
               ├─── (N) chats [como usuario_dos]
               ├─── (N) mensajes
               └─── (N) denuncias [como denunciante]

chats (1) ──── (N) mensajes

comentario_reportes (1) ──┬─── (N) comentario_reportes [respuestas]
                          └─── (N) imagen_comentarios


62: intento_comparacions (1) ──── (N) coincidencia_comparacions
63: 
64: denuncias (N) ──── (1) usuarios [denunciante]
65: denuncias (N) ──── (1) reporte_mascotas [opcional]
66: denuncias (N) ──── (1) comentario_reportes [opcional]
67: ```

---

## Tablas Principales

### usuarios
Tabla principal de autenticación y perfil de usuario.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | varchar(10) | PK | ID generado con NanoID |
| nombre | varchar | NOT NULL | Nombre completo del usuario |
| email | varchar | NOT NULL, UNIQUE | Email único para login |
| telefono | varchar | NOT NULL | Teléfono de contacto |
| password | varchar | NOT NULL | Hash bcrypt, nunca se expone en JSON |
| departamento | varchar | NOT NULL, DEFAULT '' | Departamento del usuario |
| provincia | varchar | NOT NULL, DEFAULT '' | Provincia del usuario |
| distrito | varchar | NOT NULL, DEFAULT '' | Distrito del usuario |
| foto_perfil | varchar | | URL de foto de perfil |
| bio | text | | Descripción del usuario |
| dni_verificado | boolean | DEFAULT false | Si verificó su identidad |
| rol | varchar | DEFAULT 'user' | `user` \| `moderator` \| `admin` |
| esta_baneado | boolean | DEFAULT false | Si está baneado del sistema |
| activo | boolean | DEFAULT true | Si la cuenta está activa (online/offline) |
| ultimo_login | timestamp | | Último inicio de sesión |
| creado_en | timestamp | AUTO | Fecha y hora de creación |
| actualizado_en | timestamp | AUTO | Fecha y hora de última actualización |

**Relaciones:**
- 1:N con `reporte_mascotas` (un usuario puede crear muchos reportes)
- 1:N con `comentario_reportes` (un usuario puede comentar en muchos reportes)
- 1:N con `like_reportes` (un usuario puede dar like a muchos reportes)
- 1:1 con `limite_comparacion_usuarios` (cada usuario tiene un límite de comparaciones)
- 1:N con `intento_comparacions` (un usuario puede hacer muchas búsquedas por IA)
- 1:N con `notificacions` (un usuario recibe muchas notificaciones)
- 1:N con `chats` como `usuario_uno` o `usuario_dos`
- 1:N con `mensajes` como remitente
- 1:N con `registro_moderacions` como moderador
- 1:N con `solicitud_desbaneos` como solicitante
- 1:N con `usuario_bloqueados` como bloqueador o bloqueado

---

### reporte_mascotas
Reportes de mascotas perdidas, encontradas o avistadas publicados por los usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_reporte_mascota | varchar(10) | PK | ID generado con NanoID |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Autor del reporte |
| id_chat | varchar(10) | FK → chats, NULL | Chat asociado si hay interesados |
| tipo | varchar | NOT NULL | `perro`, `gato`, etc. |
| raza | varchar | | Raza de la mascota |
| nombre | varchar | | Nombre de la mascota |
| sexo | varchar | | `H` \| `M` |
| tamanio | varchar | | Tamaño: pequeño, mediano, grande |
| color | varchar | | Color principal |
| color_secundario | varchar | | Color secundario |
| pelo | varchar | | Tipo de pelo: corto, largo, rizado |
| caracteristicas_especiales | varchar | | Marcas o señas particulares |
| descripcion | text | | Descripción detallada del avistamiento |
| estado | int | DEFAULT 2 | `1`=encontrado, `2`=perdido, `3`=avistado |
| latitud | double | | Coordenada de latitud del avistamiento |
| longitud | double | | Coordenada de longitud del avistamiento |
| fecha_avistamiento | date | | Fecha del avistamiento |
| hora_avistamiento | time | | Hora del avistamiento |
| esta_archivado | boolean | DEFAULT false | Si el reporte fue archivado por el usuario |
| ubicacion | varchar | | Texto legible geocodificado (ej: "Miraflores, Lima") |
| departamento | varchar | NOT NULL, DEFAULT '' | Departamento del avistamiento |
| provincia | varchar | NOT NULL, DEFAULT '' | Provincia del avistamiento |
| distrito | varchar | NOT NULL, DEFAULT '' | Distrito del avistamiento |
| creado_en | timestamp | AUTO | Fecha y hora de creación |
| actualizado_en | timestamp | AUTO | Fecha y hora de última actualización |

**Campos calculados (no columnas):**
- `total_comentarios`: COUNT de comentarios no eliminados
- `total_likes`: COUNT de likes

**Relaciones:**
- N:1 con `usuarios` (muchos reportes pertenecen a un usuario)
- 1:N con `imagen_mascotas` (un reporte tiene muchas imágenes)
- 1:N con `comentario_reportes` (un reporte tiene muchos comentarios)
- 1:N con `like_reportes` (un reporte tiene muchos likes)
- 1:N con `historial_reporte_mascotas` (un reporte tiene historial de cambios)
- 1:1 con `chats` (un reporte puede tener un chat asociado)
- 1:N con `coincidencia_comparacions` (un reporte puede aparecer en muchas coincidencias)

**Tabla física:** `reporte_mascotas`

---

### imagen_mascotas
Fotos asociadas a un reporte. Un reporte puede tener varias fotos. Incluye soporte para embeddings de IA para comparación visual.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_imagen_mascota | varchar(10) | PK | ID generado con NanoID |
| id_reporte_mascota | varchar(10) | FK → reporte_mascotas, NOT NULL | Reporte al que pertenece |
| url | varchar | NOT NULL | URL de la imagen almacenada |
| es_principal | boolean | DEFAULT false | Si es la foto principal del reporte |
| embedding | vector | | Vector generado por IA para comparación (pgvector) |
| embedding_modelo | varchar | | Versión del modelo usado, ej: `clip-vit-base-patch32` |
| creado_en | timestamp | AUTO | Fecha y hora de subida |

**Relaciones:**
- N:1 con `reporte_mascotas` (muchas imágenes pertenecen a un reporte)

**Notas técnicas:**
- El campo `embedding` requiere la extensión **pgvector** en PostgreSQL
- Si en el futuro se cambia de modelo, los embeddings anteriores deben regenerarse
- Por eso se guarda `embedding_modelo` para saber qué versión se usó

---

## Sistema de Comentarios y Likes

### comentario_reportes
Comentarios públicos en los reportes de mascotas. Soporta respuestas anidadas mediante `id_comentario_padre`.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_comentario | varchar(10) | PK | ID generado con NanoID |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Autor del comentario |
| id_reporte_mascota | varchar(10) | FK → reporte_mascotas, NOT NULL | Reporte comentado |
| id_comentario_padre | varchar(10) | FK → comentario_reportes, NULL | Comentario al que responde (NULL si es raíz) |
| contenido | text | NOT NULL | Texto del comentario |
| esta_eliminado | boolean | DEFAULT false | Soft delete (eliminación lógica) |
| creado_en | timestamp | AUTO | Fecha y hora de creación |
| actualizado_en | timestamp | AUTO | Fecha y hora de última edición |

**Relaciones:**
- N:1 con `usuarios` (muchos comentarios pertenecen a un usuario)
- N:1 con `reporte_mascotas` (muchos comentarios pertenecen a un reporte)
- 1:N con `comentario_reportes` (un comentario puede tener muchas respuestas)
- N:1 con `comentario_reportes` (muchas respuestas pertenecen a un comentario padre)
- 1:N con `imagen_comentarios` (un comentario puede tener imágenes adjuntas)

**Estructura de respuestas:**
```
Comentario raíz (id_comentario_padre = NULL)
  ├── Respuesta 1 (id_comentario_padre = id del raíz)
  │     └── Respuesta 1.1 (id_comentario_padre = id de Respuesta 1)
  └── Respuesta 2 (id_comentario_padre = id del raíz)
```

**Implementación actual:**
- El endpoint `GET /api/v1/reportes/{id}/comentarios` carga hasta 2 niveles de anidación
- Solo el autor puede eliminar su comentario (soft delete)

---

### imagen_comentarios
Imágenes adjuntas a comentarios de reportes.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_imagen_comentario | varchar(10) | PK | ID generado con NanoID |
| id_comentario | varchar(10) | FK → comentario_reportes, NOT NULL | Comentario al que pertenece |
| url | varchar | NOT NULL | URL de la imagen |
| creado_en | timestamp | AUTO | Fecha y hora de subida |

**Relaciones:**
- N:1 con `comentario_reportes` (muchas imágenes pertenecen a un comentario)

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### like_reportes
Registra cuando un usuario da like a un reporte de mascota. Un usuario solo puede dar like una vez por reporte.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario | varchar(10) | PK, FK → usuarios | Usuario que dio like |
| id_reporte_mascota | varchar(10) | PK, FK → reporte_mascotas | Reporte que recibió like |
| creado_en | timestamp | AUTO | Fecha y hora del like |

**Relaciones:**
- N:1 con `usuarios` (muchos likes pertenecen a un usuario)
- N:1 con `reporte_mascotas` (muchos likes pertenecen a un reporte)

**Clave primaria compuesta:** (id_usuario, id_reporte_mascota) garantiza que un usuario solo pueda dar like una vez.

**Endpoints:**
- `POST /api/v1/reportes/{id}/likes?id_usuario=xxx` → Toggle like (dar/quitar)
- `GET /api/v1/reportes/{id}/likes?id_usuario=xxx` → Ver estado y total
- `GET /api/v1/usuarios/{id}/likes` → Historial de likes del usuario

---

## Sistema de Chat

### chats
Conversación privada entre dos usuarios interesados en un reporte.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_chat | varchar(10) | PK | ID generado con NanoID |
| id_usuario_uno | varchar(10) | FK → usuarios, NOT NULL | Primer participante |
| id_usuario_dos | varchar(10) | FK → usuarios, NOT NULL | Segundo participante |
| creado_en | timestamp | AUTO | Fecha y hora de creación del chat |

**Relaciones:**
- N:1 con `usuarios` como `usuario_uno` (muchos chats pertenecen a un usuario)
- N:1 con `usuarios` como `usuario_dos` (muchos chats pertenecen a un usuario)
- 1:N con `mensajes` (un chat tiene muchos mensajes)
- 1:1 con `reporte_mascotas` (un chat puede estar asociado a un reporte)

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### mensajes
Mensajes dentro de un chat entre usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_mensaje | varchar(10) | PK | ID generado con NanoID |
| id_chat | varchar(10) | FK → chats, NOT NULL | Chat al que pertenece |
| id_remitente | varchar(10) | FK → usuarios, NOT NULL | Usuario que envió el mensaje |
| contenido | text | NOT NULL | Texto del mensaje |
| leido | boolean | DEFAULT false | Si el destinatario leyó el mensaje |
| creado_en | timestamp | AUTO | Fecha y hora de envío |

**Relaciones:**
- N:1 con `chats` (muchos mensajes pertenecen a un chat)
- N:1 con `usuarios` como remitente (muchos mensajes pertenecen a un usuario)

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

## Sistema de Comparación IA

### intento_comparacions
Registro de cada vez que un usuario sube una foto para buscar a su mascota mediante IA.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_intento_comparacion | varchar(10) | PK | ID generado con NanoID |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Usuario que realizó la búsqueda |
| imagen_subida | varchar | NOT NULL | URL de la imagen subida para comparar |
| estado | varchar | DEFAULT 'pendiente' | `pendiente` \| `procesando` \| `completado` \| `fallido` |
| creado_en | timestamp | AUTO | Fecha y hora del intento |

**Relaciones:**
- N:1 con `usuarios` (muchos intentos pertenecen a un usuario)
- 1:N con `coincidencia_comparacions` (un intento genera muchas coincidencias)

**Flujo:**
1. Usuario sube imagen → se crea registro con estado `pendiente`
2. Worker de IA procesa → estado cambia a `procesando`
3. Se generan embeddings y se comparan → estado `completado`
4. Se crean registros en `coincidencia_comparacions` con los matches

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### coincidencia_comparacions
Resultados de la IA para un intento de comparación. Por cada mascota que coincide se genera una fila con su puntaje.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_coincidencia | varchar(10) | PK | ID generado con NanoID |
| id_intento | varchar(10) | FK → intento_comparacions, NOT NULL | Intento que generó esta coincidencia |
| id_reporte_mascota_coincidente | varchar(10) | FK → reporte_mascotas, NOT NULL | Reporte que coincide |
| puntaje_similitud | float | | Valor entre 0 y 1 dado por la IA (cosine similarity) |
| revisado_por_usuario | boolean | DEFAULT false | Si el usuario ya vio este resultado |
| creado_en | timestamp | AUTO | Fecha y hora del match |

**Relaciones:**
- N:1 con `intento_comparacions` (muchas coincidencias pertenecen a un intento)
- N:1 con `reporte_mascotas` (muchas coincidencias apuntan a un reporte)

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### limite_comparacion_usuarios
Controla cuántos intentos de comparación por IA le quedan a cada usuario. En el futuro puede aumentarse si el usuario paga.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_limite_comparacion | uuid | PK | ID generado por PostgreSQL |
| id_usuario | varchar(10) | FK → usuarios, UNIQUE, NOT NULL | Usuario al que pertenece el límite |
| intentos_usados | int | DEFAULT 0 | Cuántos intentos ya usó |
| intentos_maximos | int | DEFAULT 3 | Límite permitido (aumenta con plan premium) |
| actualizado_en | timestamp | AUTO | Fecha y hora de última actualización |

**Relaciones:**
- 1:1 con `usuarios` (cada usuario tiene un único límite)

**Lógica de negocio:**
- Usuarios gratuitos: 3 intentos
- Usuarios premium: límite mayor (configurable)
- Se incrementa `intentos_usados` cada vez que se crea un `intento_comparacions`

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

## Sistema de Moderación

### registro_moderacions
Registra todas las acciones tomadas por los moderadores del sistema.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_moderacion | uuid | PK | ID generado por PostgreSQL |
| id_usuario_moderador | uuid | FK → usuarios, NOT NULL | Moderador que realizó la acción |
| accion | varchar | NOT NULL | `eliminar_publicacion` \| `banear_usuario` \| `eliminar_comentario` |
| tipo_objetivo | varchar | NOT NULL | `reporte` \| `comentario` \| `usuario` |
| id_objetivo | uuid | NOT NULL | ID del objeto moderado |
| razon | varchar | NOT NULL | Justificación de la acción |
| revertido | boolean | DEFAULT false | Si la acción fue revertida |
| id_usuario_revertidor | uuid | FK → usuarios, NULL | Quién revirtió la acción |
| revertido_en | timestamp | NULL | Fecha y hora de reversión |
| creado_en | timestamp | AUTO | Fecha y hora de la acción |

**Relaciones:**
- N:1 con `usuarios` como moderador (muchas acciones pertenecen a un moderador)
- N:1 con `usuarios` como revertidor (muchas reversiones pertenecen a un admin)

**Flujo:**
1. Moderador elimina contenido o banea usuario → se crea registro
2. Admin puede revertir → se actualiza `revertido = true` y se registra quién y cuándo

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### solicitud_desbaneos
Gestiona las apelaciones de usuarios baneados del sistema.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_solicitud_desbaneo | uuid | PK | ID generado por PostgreSQL |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Usuario baneado que solicita desbaneo |
| mensaje | text | NOT NULL | Justificación del usuario |
| estado | varchar | DEFAULT 'pendiente' | `pendiente` \| `aceptado` \| `rechazado` |
| respuesta | text | NULL | Respuesta del moderador |
| id_usuario_moderador | varchar(10) | FK → usuarios, NULL | Moderador que revisó la solicitud |
| revisado_en | timestamp | NULL | Fecha y hora de revisión |
| creado_en | timestamp | AUTO | Fecha y hora de la solicitud |

**Relaciones:**
- N:1 con `usuarios` como solicitante (muchas solicitudes pertenecen a un usuario)
- N:1 con `usuarios` como moderador (muchas revisiones pertenecen a un moderador)

**Flujo:**
1. Usuario baneado envía solicitud → estado `pendiente`
2. Moderador revisa → cambia a `aceptado` o `rechazado`
3. Si se acepta, se actualiza `usuarios.esta_baneado = false`

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### usuario_bloqueados
Gestiona la lista de usuarios bloqueados por otros usuarios (bloqueo personal, no baneo del sistema).

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_usuario_bloqueado | uuid | PK | ID generado por PostgreSQL |
| id_usuario_que_bloquea | uuid | FK → usuarios, NOT NULL | Usuario que realiza el bloqueo |
| id_usuario_que_es_bloqueado | uuid | FK → usuarios, NOT NULL | Usuario que es bloqueado |
| razon | text | | Motivo del bloqueo (opcional) |
| creado_en | timestamp | AUTO | Fecha y hora del bloqueo |

**Relaciones:**
- N:1 con `usuarios` como bloqueador (un usuario puede bloquear a muchos)
- N:1 con `usuarios` como bloqueado (un usuario puede ser bloqueado por muchos)

**Lógica de negocio:**
- Si A bloquea a B, B no puede:
  - Ver reportes de A
  - Comentar en reportes de A
  - Enviar mensajes a A
- Es unidireccional: B puede seguir viendo a A a menos que B también bloquee a A

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### denuncias
Reportes realizados por usuarios sobre contenido inapropiado.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_denuncia | varchar(10) | PK | ID generado con NanoID |
| id_denunciante | varchar(10) | FK → usuarios, NOT NULL | Usuario que realiza la denuncia |
| tipo_objetivo | varchar | NOT NULL | `reporte` \| `comentario` \| `perfil` |
| id_objetivo | varchar(10) | NOT NULL | ID del objeto denunciado |
| motivo | varchar | NOT NULL | `spam` \| `contenido_inapropiado` \| `informacion_falsa` \| `acoso` \| `otro` |
| descripcion | text | | Detalles adicionales |
| estado | varchar | DEFAULT 'pendiente' | `pendiente` \| `revisada` \| `descartada` |
| creado_en | timestamp | AUTO | Fecha de creación |
| revisado_en | timestamp | | Fecha de revisión por staff |

**Relaciones:**
- N:1 con `usuarios` (muchas denuncias realizadas por un usuario)
- Relación polimórfica manual con `reporte_mascotas`, `comentario_reportes` o `usuarios` según `tipo_objetivo`.

---

## Auditoría y Logs

### historial_reporte_mascotas
Auditoría de cambios en los reportes. Cada vez que se edita un campo se registra una fila.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_historial_reporte | uuid | PK | ID generado por PostgreSQL |
| id_reporte_mascota | varchar(10) | FK → reporte_mascotas, NOT NULL | Reporte modificado |
| campo_modificado | varchar | NOT NULL | Nombre del campo que cambió |
| valor_anterior | text | | Valor antes del cambio |
| valor_nuevo | text | | Valor después del cambio |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Quién hizo el cambio |
| modificado_en | timestamp | AUTO | Fecha y hora del cambio |

**Relaciones:**
- N:1 con `reporte_mascotas` (muchos cambios pertenecen a un reporte)
- N:1 con `usuarios` (muchos cambios pertenecen a un usuario)

**Ejemplo de uso:**
```
campo_modificado: "estado"
valor_anterior: "2" (perdido)
valor_nuevo: "1" (encontrado)
```

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### registro_usos
Log de auditoría y analytics de acciones realizadas por los usuarios.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_registro_uso | uuid | PK | ID generado por PostgreSQL |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Usuario que realizó la acción |
| accion | varchar | NOT NULL | `comparar` \| `publicar` \| `editar` \| `eliminar` |
| entidad_tipo | varchar | | `reporte` \| `comparacion` \| `comentario` |
| id_entidad | varchar(10) | | ID del objeto sobre el que actuó |
| ip | varchar | | IP desde donde se realizó la acción |
| creado_en | timestamp | AUTO | Fecha y hora de la acción |

**Relaciones:**
- N:1 con `usuarios` (muchos registros pertenecen a un usuario)

**Uso:**
- Analytics: reportes de actividad, usuarios más activos
- Auditoría: rastrear acciones sospechosas
- Compliance: cumplir con regulaciones de privacidad

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

### notificacions
Centraliza las alertas del sistema enviadas a los usuarios para mostrar en tiempo real o diferido.

| Campo | Tipo | Restricciones | Descripción |
|---|---|---|---|
| id_notificacion | varchar(10) | PK | ID generado con NanoID |
| id_usuario | varchar(10) | FK → usuarios, NOT NULL | Usuario que recibe la notificación |
| id_actor | varchar(10) | FK → usuarios, NULL | Usuario que disparó la acción (ej: quien dio like) |
| tipo | varchar | NOT NULL | `LIKE`, `COMENTARIO`, `RESPUESTA`, `MATCH_IA`, `MODERACION` |
| mensaje | text | NOT NULL | Texto descriptivo de la notificación |
| entidad_tipo | varchar | | `REPORTE`, `COMENTARIO`, `DENUNCIA`, `USUARIO` |
| id_entidad | varchar(10) | | ID del objeto relacionado para redirección |
| leido | boolean | DEFAULT false | Si el usuario leyó la notificación |
| leido_en | timestamp | NULL | Fecha y hora de lectura |
| creado_en | timestamp | AUTO | Fecha y hora de creación |

**Relaciones:**
- N:1 con `usuarios` (destinatario)
- N:1 con `usuarios` (actor)

**Tipos de notificaciones:**
- `LIKE`: "A [Actor] le gustó tu reporte"
- `COMENTARIO`: "[Actor] comentó en tu reporte"
- `RESPUESTA`: "[Actor] respondió a tu comentario"
- `MATCH_IA`: "¡Encontramos una mascota similar a la tuya!"
- `MODERACION`: "Tu contenido fue moderado por [Razon]"

**Nota:** Esta funcionalidad está definida en el modelo pero no implementada en los handlers actuales.

---

## Notas Técnicas

### Tipos de ID
El proyecto usa dos estrategias de generación de IDs:

1. **NanoID (varchar 10)**: Para entidades de uso frecuente
   - `usuarios`, `reporte_mascotas`, `imagen_mascotas`, `comentario_reportes`, `like_reportes`, `chats`, `mensajes`, `notificacions`
   - Ventajas: más cortos, legibles en URLs, colisión prácticamente imposible

2. **UUID**: Para entidades de auditoría y moderación
   - `historial_reporte_mascotas`, `intento_comparacions`, `coincidencia_comparacions`, `limite_comparacion_usuarios`, `registro_usos`, `registro_moderacions`, `solicitud_desbaneos`, `usuario_bloqueados`
   - Ventajas: estándar PostgreSQL, generación nativa

**Inconsistencia detectada:** Algunas entidades mezclan tipos (ej: `historial_reporte_mascotas` usa uuid pero referencia varchar). Esto debe corregirse en una migración futura.

### Extensiones PostgreSQL Requeridas

```sql
CREATE EXTENSION IF NOT EXISTS vector;
```

La extensión `pgvector` es necesaria para el campo `embedding` en `imagen_mascotas`.

### Soft Delete vs Hard Delete

- **Soft delete**: `comentario_reportes` (campo `esta_eliminado`)
- **Hard delete**: `reporte_mascotas`, `usuarios`, `like_reportes`

**Recomendación:** Estandarizar en soft delete para todas las entidades principales para permitir auditoría.

### Índices Recomendados

```sql
-- Búsquedas frecuentes
CREATE INDEX idx_reportes_estado ON reporte_mascotas(estado);
CREATE INDEX idx_reportes_ubicacion ON reporte_mascotas USING gin(to_tsvector('spanish', ubicacion));
CREATE INDEX idx_reportes_creado_en ON reporte_mascotas(creado_en DESC);

-- Relaciones
CREATE INDEX idx_comentarios_reporte ON comentario_reportes(id_reporte_mascota);
CREATE INDEX idx_comentarios_padre ON comentario_reportes(id_comentario_padre);
CREATE INDEX idx_likes_reporte ON like_reportes(id_reporte_mascota);
CREATE INDEX idx_imagenes_reporte ON imagen_mascotas(id_reporte_mascota);

-- Búsqueda por vector (pgvector)
CREATE INDEX idx_imagenes_embedding ON imagen_mascotas USING ivfflat (embedding vector_cosine_ops);
```

### Migraciones Pendientes

1. Estandarizar tipos de ID (varchar vs uuid)
2. Agregar constraints de foreign key (actualmente deshabilitadas en GORM)
3. Agregar índices de performance
4. Implementar soft delete en todas las entidades principales
5. Agregar campos `creado_por` y `actualizado_por` para auditoría completa

---

## Endpoints Implementados vs Definidos

### ✅ Implementados
- Autenticación: `POST /auth/login`
- Reportes: CRUD completo
- Usuarios: CRUD completo + stats
- Comentarios: Crear, listar, responder, eliminar
- Likes: Toggle, obtener estado, historial por usuario

### ❌ No Implementados (solo modelo)
- Chat y mensajes
- Sistema de comparación IA (intentos, coincidencias, límites)
- Sistema de moderación (registros, solicitudes desbaneo)
- Bloqueo de usuarios
- Notificaciones
- Historial de cambios en reportes
- Registro de uso (analytics)
- Imágenes en comentarios

---

## Diagrama ER Simplificado

```
┌─────────────┐
│  usuarios   │
└──────┬──────┘
       │
       ├──────────────────────────────────┐
       │                                  │
       ▼                                  ▼
┌──────────────────┐            ┌─────────────────┐
│ reporte_mascotas │◄───────────┤ comentario_     │
└────────┬─────────┘            │   reportes      │
         │                      └─────────────────┘
         │                               │
         ├───────────┐                   │
         │           │                   │
         ▼           ▼                   ▼
┌──────────────┐ ┌──────────┐  ┌──────────────────┐
│imagen_       │ │  like_   │  │imagen_           │
│  mascotas    │ │ reportes │  │  comentarios     │
└──────────────┘ └──────────┘  └──────────────────┘
```

---

**Última actualización:** 2024-04-15  
**Versión del esquema:** 1.0  
**Estado:** Documentación completa con todas las relaciones y campos actuales
