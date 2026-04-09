package dto

// CreateUsuarioRequest define los campos necesarios para el registro de un nuevo usuario.
type CreateUsuarioRequest struct {
	Nombre   string `json:"nombre" binding:"required" example:"Juan Perez"`
	Email    string `json:"email" binding:"required" example:"juan@example.com"`
	Password string `json:"password" binding:"required" example:"segura123"`
	Telefono string `json:"telefono" binding:"required" example:"+51999888777"`
	Ciudad   string `json:"ciudad" binding:"required" example:"Lima"`
	Distrito string `json:"distrito" binding:"required" example:"Miraflores"`
}

// UpdateUsuarioRequest define los campos que un usuario puede actualizar voluntariamente.
type UpdateUsuarioRequest struct {
	Nombre     string `json:"nombre" example:"Juan Perez"`
	Telefono   string `json:"telefono" example:"+51999888777"`
	Ciudad     string `json:"ciudad" example:"Lima"`
	Distrito   string `json:"distrito" example:"Miraflores"`
	Bio        string `json:"bio" example:"Amante de los perros."`
	FotoPerfil string `json:"foto_perfil" example:"https://ejemplo.com/foto.jpg"`
}
