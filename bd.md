# Huellitas al Rescate - Documentación de Base de Datos

## Índice
- [Huellitas al Rescate - Documentación de Base de Datos](#huellitas-al-rescate---documentación-de-base-de-datos)
  - [Índice](#índice)
  - [usuarios](#usuarios)
  - [reportes\_mascotas](#reportes_mascotas)
  - [historial\_reportes\_mascotas](#historial_reportes_mascotas)
  - [imagenes\_mascotas](#imagenes_mascotas)
  - [intentos\_comparacion](#intentos_comparacion)
  - [limites\_comparacion\_usuario](#limites_comparacion_usuario)
  - [coincidencias\_comparacion](#coincidencias_comparacion)
  - [imagenes\_comentario](#imagenes_comentario)
  - [notificaciones](#notificaciones)
  - [registros\_moderacion](#registros_moderacion)
  - [solicitudes\_desbaneo](#solicitudes_desbaneo)
  - [usuarios\_bloqueados](#usuarios_bloqueados)
  - [chats](#chats)
  - [mensajes](#mensajes)
  - [Diagrama de relaciones resumido](#diagrama-de-relaciones-resumido)

---

## usuarios
Tabla principal de autenticación y perfil de usuario.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| nombre | varchar | Nombre completo |
| email | varchar | Email único |
| telefono | varchar | Teléfono de contacto |
| password | varchar | Hash de contraseña, nunca se expone |
| ciudad | varchar | Ciudad del usuario |
| distrito | varchar | Distrito del usuario |
| foto_perfil | varchar | URL de foto de perfil |
| bio | text | Descripción del usuario |
| dni_verificado | boolean | Si verificó su identidad |
| rol | varchar | `user` \| `moderador` \| `admin` |
| esta_baneado | boolean | Si está baneado |
| activo | boolean | Si la cuenta está activa |
| ultimo_login | timestamp | Último inicio de sesión |
| creado_en | timestamp | Fecha y hora de creación |
| actualizado_en | timestamp | Fecha y hora de última actualización |

---

## reportes_mascotas
Reportes de mascotas perdidas, encontradas o avistadas publicados por los usuarios.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| chat_id | uuid | FK → chats, null si no tiene chat asociado |
| tipo | varchar | `perro`, `gato`, etc. |
| raza | varchar | Raza de la mascota |
| nombre | varchar | Nombre de la mascota |
| sexo | varchar | `H` \| `M` |
| tamanio | varchar | Tamaño de la mascota |
| color | varchar | Color principal |
| color_secundario | varchar | Color secundario |
| pelo | varchar | Tipo de pelo |
| caracteristicas_especiales | varchar | Marcas o señas particulares |
| descripcion | text | Descripción detallada |
| estado | varchar | `perdido` \| `encontrado` \| `avistado` |
| latitud | double | Coordenada de latitud del avistamiento |
| longitud | double | Coordenada de longitud del avistamiento |
| fecha_avistamiento | date | Fecha del avistamiento |
| hora_avistamiento | time | Hora del avistamiento |
| esta_archivado | boolean | Si el reporte fue archivado |
| creado_en | timestamp | Fecha y hora de creación |
| actualizado_en | timestamp | Fecha y hora de última actualización |

---

## historial_reportes_mascotas
Auditoría de cambios en los reportes. Cada vez que se edita un campo se registra una fila.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| reporte_mascota_id | uuid | FK → reportes_mascotas |
| campo_modificado | varchar | Nombre del campo que cambió |
| valor_anterior | text | Valor antes del cambio |
| valor_nuevo | text | Valor después del cambio |
| modificado_por | uuid | FK → usuarios, quién hizo el cambio |
| modificado_en | timestamp | Fecha y hora del cambio |

---

## imagenes_mascotas
Fotos asociadas a un reporte. Un reporte puede tener varias fotos. Incluye soporte para embeddings de IA para comparación visual.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| reporte_mascota_id | uuid | FK → reportes_mascotas |
| url | varchar | URL de la imagen |
| es_principal | boolean | Si es la foto principal del reporte |
| embedding | vector | Vector generado por la IA para comparación |
| embedding_modelo | varchar | Versión del modelo usado, ej: `clip-vit-b32` |
| creado_en | timestamp | Fecha y hora de subida |

> **Nota:** El campo `embedding` requiere la extensión **pgvector** en PostgreSQL. Si en el futuro se cambia de modelo, los embeddings anteriores deben regenerarse — por eso se guarda `embedding_modelo`.

---

## intentos_comparacion
Registro de cada vez que un usuario sube una foto para buscar a su mascota mediante IA.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| imagen_subida | varchar | URL de la imagen subida |
| estado | varchar | `pendiente` \| `procesando` \| `completado` \| `fallido` |
| creado_en | timestamp | Fecha y hora del intento |

---

## limites_comparacion_usuario
Controla cuántos intentos de comparación por IA le quedan a cada usuario. En el futuro puede aumentarse si el usuario paga.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK único → usuarios |
| intentos_usados | int | Cuántos intentos ya usó |
| intentos_maximos | int | Límite permitido, default 3 |
| actualizado_en | timestamp | Fecha y hora de última actualización |

---

## coincidencias_comparacion
Resultados de la IA para un intento de comparación. Por cada mascota que coincide se genera una fila con su puntaje.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| intento_id | uuid | FK → intentos_comparacion |
| reporte_mascota_coincidente_id | uuid | FK → reportes_mascotas |
| puntaje_similitud | float | Valor entre 0 y 1 dado por la IA |
| revisado_por_usuario | boolean | Si el usuario ya vio este resultado |
| creado_en | timestamp | Fecha y hora del match |


---

## imagenes_comentario
Fotos adjuntas a un comentario. Un comentario puede tener varias fotos.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| comentario_id | uuid | FK → comentarios_reporte |
| url | varchar | URL de la imagen |
| creado_en | timestamp | Fecha y hora de subida |

---

## notificaciones
Notificaciones enviadas a los usuarios. Incluye referencia al objeto que generó la notificación para poder redirigir al usuario.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| tipo | varchar | `match` \| `comentario` \| `reclamo` \| `moderacion` |
| mensaje | text | Texto de la notificación |
| entidad_tipo | varchar | `reporte` \| `comentario` \| `reclamo` |
| entidad_id | uuid | ID del objeto que generó la notificación |
| leido | boolean | Si fue leída |
| leido_en | timestamp | Cuándo fue leída, null hasta que se lea |
| creado_en | timestamp | Fecha y hora de creación |

---

## registros_moderacion
Log de todas las acciones realizadas por moderadores. Soporta reversión de acciones por un admin.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| moderador_id | uuid | FK → usuarios |
| accion | varchar | `eliminar_publicacion` \| `banear_usuario` \| `eliminar_comentario` |
| tipo_objetivo | varchar | `reporte` \| `comentario` \| `usuario` |
| objetivo_id | uuid | ID del objeto afectado |
| razon | text | Justificación obligatoria |
| revertido | boolean | Si la acción fue revertida |
| revertido_por | uuid | FK → usuarios, null hasta que se revierta |
| revertido_en | timestamp | Cuándo fue revertida, null hasta que se revierta |
| creado_en | timestamp | Fecha y hora de la acción |

---

## solicitudes_desbaneo
Solicitudes enviadas por usuarios baneados para apelar su baneo.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| mensaje | text | Justificación del usuario |
| estado | varchar | `pendiente` \| `aceptado` \| `rechazado` |
| respuesta | text | Respuesta del moderador, null hasta que se revise |
| revisado_por | uuid | FK → usuarios, null hasta que se revise |
| revisado_en | timestamp | Cuándo fue revisada, null hasta que se revise |
| creado_en | timestamp | Fecha y hora de la solicitud |

---

## usuarios_bloqueados
Registro de bloqueos entre usuarios. Un usuario bloqueado no puede comentar ni contactar al que lo bloqueó.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios, quien bloquea |
| usuario_bloqueado_id | uuid | FK → usuarios, quien es bloqueado |
| razon | text | Motivo opcional |
| creado_en | timestamp | Fecha y hora del bloqueo |

> **Índice único** sobre `(usuario_id, usuario_bloqueado_id)` para evitar bloqueos duplicados.

---

## chats
Conversaciones privadas entre dos usuarios. Puede estar asociado a un reporte o ser independiente.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_uno_id | uuid | FK → usuarios |
| usuario_dos_id | uuid | FK → usuarios |
| creado_en | timestamp | Fecha y hora de creación |

> **Índice único** sobre `(usuario_uno_id, usuario_dos_id)` para evitar chats duplicados entre los mismos usuarios.

---

## mensajes
Mensajes dentro de un chat.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| chat_id | uuid | FK → chats |
| remitente_id | uuid | FK → usuarios |
| contenido | text | Texto del mensaje |
| leido | boolean | Si fue leído por el destinatario |
| creado_en | timestamp | Fecha y hora del mensaje |

---

## Diagrama de relaciones resumido
usuarios
├── reportes_mascotas
│   ├── imagenes_mascotas
│   ├── historial_reportes_mascotas
│   └── comentarios_reporte
│       └── imagenes_comentario
├── intentos_comparacion
│   └── coincidencias_comparacion
├── limites_comparacion_usuario
├── registros_uso
├── notificaciones
├── registros_moderacion
├── solicitudes_desbaneo
├── usuarios_bloqueados
└── chats
    └── mensajes