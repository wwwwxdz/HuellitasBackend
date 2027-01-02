package dto

type CreateChatRequest struct {
	IDUsuarioDos   string `json:"id_usuario_dos" example:"uuid-de-otro-usuario"`
	IDOrganizacion string `json:"id_organizacion" example:"uuid-de-organizacion"`
}
