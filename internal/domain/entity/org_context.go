package entity

import "context"

type orgContextKey struct{}

// WithActiveOrganizacion adjunta al contexto la organización aprobada en nombre de la cual actúa el usuario.
func WithActiveOrganizacion(ctx context.Context, org *Organizacion) context.Context {
	if org == nil || org.IDOrganizacion == "" {
		return ctx
	}
	return context.WithValue(ctx, orgContextKey{}, org)
}

// ActiveOrganizacionFromContext devuelve la organización activa del contexto, o nil si actúa como persona.
func ActiveOrganizacionFromContext(ctx context.Context) *Organizacion {
	if ctx == nil {
		return nil
	}
	if org, ok := ctx.Value(orgContextKey{}).(*Organizacion); ok && org != nil && org.IDOrganizacion != "" {
		return org
	}
	return nil
}

// ActiveOrganizacionIDFromContext devuelve el UUID de la organización activa, o "" si actúa como persona.
func ActiveOrganizacionIDFromContext(ctx context.Context) string {
	if org := ActiveOrganizacionFromContext(ctx); org != nil {
		return org.IDOrganizacion
	}
	return ""
}
