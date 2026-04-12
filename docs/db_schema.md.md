# Huellitas al Rescate - Documentación de Base de Datos

## Índice
1. [usuarios](#usuarios)
2. [reportes_mascotas](#reportes_mascotas)
3. [historial_reportes_mascotas](#historial_reportes_mascotas)
4. [imagenes_mascotas](#imagenes_mascotas)
5. [intentos_comparacion](#intentos_comparacion)
6. [limites_comparacion_usuario](#limites_comparacion_usuario)
7. [coincidencias_comparacion](#coincidencias_comparacion)
8. [registros_uso](#registros_uso)
9. [comentarios_reporte](#comentarios_reporte)
10. [imagenes_comentario](#imagenes_comentario)
11. [notificaciones](#notificaciones)
12. [registros_moderacion](#registros_moderacion)
13. [solicitudes_desbaneo](#solicitudes_desbaneo)
14. [usuarios_bloqueados](#usuarios_bloqueados)
15. [chats](#chats)
16. [mensajes](#mensajes)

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

## registros_uso
Log de auditoría y analytics de acciones realizadas por los usuarios.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| accion | varchar | `comparar` \| `publicar` \| `editar` \| `eliminar` |
| entidad_tipo | varchar | `reporte` \| `comparacion` \| `comentario` |
| entidad_id | uuid | ID del objeto sobre el que actuó |
| ip | varchar | IP desde donde se realizó la acción |
| creado_en | timestamp | Fecha y hora de la acción |

---

## comentarios_reporte
Comentarios públicos en los reportes de mascotas. Soporta respuestas anidadas mediante `comentario_padre_id`.

| Campo | Tipo | Descripción |
|---|---|---|
| id | uuid | PK |
| usuario_id | uuid | FK → usuarios |
| reporte_mascota_id | uuid | FK → reportes_mascotas |
| comentario_padre_id | uuid | FK → comentarios_reporte, null si es raíz |
| contenido | text | Texto del comentario |
| esta_eliminado | boolean | Soft delete |
| creado_en | timestamp | Fecha y hora de creación |
| actualizado_en | timestamp | Fecha y hora de última edición |

**Estructura de respuestas:**