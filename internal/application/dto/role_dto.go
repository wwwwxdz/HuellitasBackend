package dto

import "mascotas/internal/domain/entity"

type CreateRoleRequest struct {
	Nombre      string            `json:"nombre" binding:"required"`
	Slug        string            `json:"slug" binding:"required"`
	Color       string            `json:"color"`
	Descripcion string            `json:"descripcion"`
	Permisos    entity.PermisoList `json:"permisos"`
}

type UpdateRoleRequest struct {
	Nombre      *string            `json:"nombre"`
	Slug        *string            `json:"slug"`
	Color       *string            `json:"color"`
	Descripcion *string            `json:"descripcion"`
	Permisos    *entity.PermisoList `json:"permisos"`
}

type RoleDTO struct {
	IDRole      string            `json:"id_role"`
	Nombre      string            `json:"nombre"`
	Slug        string            `json:"slug"`
	Color       string            `json:"color"`
	Descripcion string            `json:"descripcion"`
	Permisos    entity.PermisoList `json:"permisos"`
}

func ToRoleDTO(r entity.Role) RoleDTO {
	return RoleDTO{
		IDRole:      r.IDRole,
		Nombre:      r.Nombre,
		Slug:        r.Slug,
		Color:       r.Color,
		Descripcion: r.Descripcion,
		Permisos:    r.Permisos,
	}
}

func ToRoleDTOList(roles []entity.Role) []RoleDTO {
	dtos := make([]RoleDTO, len(roles))
	for i, r := range roles {
		dtos[i] = ToRoleDTO(r)
	}
	return dtos
}
