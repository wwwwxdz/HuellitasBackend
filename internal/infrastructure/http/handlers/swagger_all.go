package handlers

import (
	"mascotas/internal/application/dto"
	"mascotas/internal/domain/entity"
)

// --- AUTENTICACIÓN ---

// Login godoc
// @Summary      Iniciar sesión
// @Description  Autentica a un usuario y devuelve un token JWT con su perfil reducido
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credenciales  body      dto.LoginRequest  true  "Credenciales de acceso"
// @Success      200           {object}  dto.LoginResponse
// @Router       /auth/login [post]
func _Login() {}

// Logout godoc
// @Summary      Cerrar sesión
// @Description  Invalida el token actual del usuario
// @Tags         auth
// @Security     ApiKeyAuth
// @Success      200  {object}  map[string]string
// @Router       /auth/logout [post]
func _Logout() {}

// --- REPORTES Y COMENTARIOS ---

// ArchivarReporte godoc
// @Summary      Archivar reporte
// @Description  Cambia el estado de un reporte a archivado para que no aparezca en búsquedas públicas
// @Tags         reportes
// @Param        id   path      string  true  "ID del reporte"
// @Success      200  {object}  map[string]string
// @Router       /reportes/{id}/archivar [post]
func _ArchivarReporte() {}

// CrearComentario godoc
// @Summary      Comentar reporte
// @Description  Agrega un comentario a un reporte de mascota
// @Tags         reportes
// @Accept       json
// @Param        id          path      string                     true  "ID del reporte"
// @Param        comentario  body      dto.CreateComentarioRequest  true  "Contenido del comentario"
// @Success      201         {object}  entity.ComentarioReporte
// @Router       /reportes/{id}/comentarios [post]
func _CrearComentario() {}

// ResponderComentario godoc
// @Summary      Responder comentario
// @Description  Responde a un comentario existente
// @Tags         reportes
// @Accept       json
// @Param        id        path      string                     true  "ID del comentario original"
// @Param        respuesta body      dto.CreateComentarioRequest  true  "Contenido de la respuesta"
// @Success      201       {object}  entity.ComentarioReporte
// @Router       /comentarios/{id}/responder [post]
func _ResponderComentario() {}

// --- MENSAJERÍA ---

// ListarChats godoc
// @Summary      Listar chats
// @Description  Obtiene la lista de conversaciones del usuario autenticado
// @Tags         mensajeria
// @Produce      json
// @Success      200      {array}   dto.ChatDTO
// @Router       /chats/ [get]
func _ListarChats() {}

// CrearChat godoc
// @Summary      Crear chat
// @Description  Inicia una nueva conversación con otro usuario
// @Tags         mensajeria
// @Accept       json
// @Produce      json
// @Param        chat  body      dto.CreateChatRequest  true  "ID del destinatario"
// @Success      201   {object}  dto.ChatDTO
// @Router       /chats [post]
func _CrearChat() {}

// EnviarMensaje godoc
// @Summary      Enviar mensaje
// @Description  Envía un mensaje a un chat específico
// @Tags         mensajeria
// @Accept       json
// @Produce      json
// @Param        id       path      string                true  "ID del chat"
// @Param        mensaje  body      dto.CreateMensajeRequest  true  "Contenido del mensaje"
// @Success      201      {object}  dto.MensajeDTO
// @Router       /chats/{id}/mensajes [post]
func _EnviarMensaje() {}

// --- MODERACIÓN ---

// BanearUsuario godoc
// @Summary      Banear usuario
// @Description  Banea a un usuario de la plataforma por una razón específica (Admin/Moderador)
// @Tags         moderacion
// @Accept       json
// @Param        id     path      string                  true  "ID del usuario a banear"
// @Param        datos  body      dto.BanearUsuarioRequest  true  "Razón del baneo"
// @Success      200    {object}  map[string]string
// @Router       /moderacion/banear/{id} [post]
func _BanearUsuario() {}

// DesbanearUsuario godoc
// @Summary      Desbanear usuario
// @Description  Levanta el baneo de un usuario (Admin/Moderador)
// @Tags         moderacion
// @Param        id   path      string  true  "ID del usuario a desbanear"
// @Success      200  {object}  map[string]string
// @Router       /moderacion/desbanear/{id} [post]
func _DesbanearUsuario() {}

// SolicitarDesbaneo godoc
// @Summary      Solicitar desbaneo
// @Description  Permite a un usuario baneado enviar una apelación
// @Tags         moderacion
// @Accept       json
// @Param        solicitud  body      dto.CreateSolicitudDesbaneoRequest  true  "Mensaje de apelación"
// @Success      201        {object}  map[string]string
// @Router       /solicitudes-desbaneo [post]
func _SolicitarDesbaneo() {}

// BloquearUsuario godoc
// @Summary      Bloquear usuario
// @Description  Bloquea a un usuario para no recibir más mensajes de él
// @Tags         usuarios
// @Accept       json
// @Param        id     path      string                    true  "ID del usuario a bloquear"
// @Param        datos  body      dto.BloquearUsuarioRequest  false "Razón opcional"
// @Success      201    {object}  map[string]string
// @Router       /usuarios/{id}/bloquear [post]
func _BloquearUsuario() {}

// --- NOTIFICACIONES ---

// ListarNotificaciones godoc
// @Summary      Listar notificaciones
// @Description  Obtiene las notificaciones del usuario autenticado
// @Tags         notificaciones
// @Produce      json
// @Success      200      {array}   entity.Notificacion
// @Router       /notificaciones/ [get]
func _ListarNotificaciones() {}

// CrearNotificacion godoc
// @Summary      Crear notificación
// @Description  Envía una notificación a un usuario (Uso interno/Sistema)
// @Tags         notificaciones
// @Accept       json
// @Param        datos  body      dto.CreateNotificacionRequest  true  "Datos de la notificación"
// @Success      201    {object}  entity.Notificacion
// @Router       /notificaciones [post]
func _CrearNotificacion() {}

// --- OTROS ---

// IntentarComparacion godoc
// @Summary      Búsqueda IA
// @Description  Sube una foto para buscar mascotas similares usando IA
// @Tags         IA
// @Accept       multipart/form-data
// @Produce      json
// @Param        imagen  formData  file  true  "Imagen de la mascota"
// @Success      202      {object}  dto.IntentoComparacionDTO
// @Router       /ia/comparar [post]
func _IntentarComparacion() {}

func _UsageTricks() {
	var _ entity.Usuario
	var _ dto.ChatDTO
}
