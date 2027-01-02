package middleware

import (
	"mascotas/internal/domain/entity"
	"mascotas/internal/domain/repository"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ResolveActiveOrganizacion lee el header X-Organization-ID (o query ?org_id= en WebSockets) y,
// si el usuario autenticado es miembro autorizado de esa organización aprobada, la adjunta al request context.
// Si strict=true (escrituras como comentar o dar like), devuelve 403 ante una organización inválida o no autorizada.
func ResolveActiveOrganizacion(orgRepo repository.OrganizacionRepository, strict bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawOrgID := strings.TrimSpace(c.GetHeader("X-Organization-ID"))
		if rawOrgID == "" {
			rawOrgID = strings.TrimSpace(c.Query("org_id"))
		}
		if rawOrgID == "" || orgRepo == nil {
			c.Next()
			return
		}

		idUsuario := c.GetString("id_usuario")
		if idUsuario == "" {
			// Sin sesión autenticada no se puede actuar como organización
			c.Next()
			return
		}

		if _, err := uuid.Parse(rawOrgID); err != nil {
			if strict {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "X-Organization-ID inválido"})
				return
			}
			c.Next()
			return
		}

		org, err := orgRepo.GetApprovedForMember(c.Request.Context(), rawOrgID, idUsuario)
		if err != nil || org == nil || !entity.IsValidOrgRol(org.MiRol) {
			if strict {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "la organización no existe, no está aprobada o no tienes permiso para actuar como ella"})
				return
			}
			c.Next()
			return
		}

		ctx := entity.WithActiveOrganizacion(c.Request.Context(), org)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
