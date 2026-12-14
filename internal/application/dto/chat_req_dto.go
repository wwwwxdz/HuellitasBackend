package dto

type CreateChatRequest struct {
	IDUsuarioDos string `json:"id_usuario_dos" binding:"required" example:"uuid-de-otro-usuario"`
}
