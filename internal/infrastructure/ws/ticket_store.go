package ws

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

const wsTicketTTL = 30 * time.Second

// WSTicketClaims representa los datos mínimos de sesión asociados a un ticket WebSocket de un solo uso.
type WSTicketClaims struct {
	IDUsuario   string
	Email       interface{}
	Rol         interface{}
	Permisos    interface{}
	EstaBaneado bool
}

type wsTicketEntry struct {
	claims    WSTicketClaims
	expiresAt time.Time
}

var (
	ticketMu    sync.Mutex
	ticketStore = make(map[string]wsTicketEntry)
)

// IssueTicket genera un ticket aleatorio criptográfico de un solo uso válido por 30 segundos.
func IssueTicket(claims WSTicketClaims) (string, int, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", 0, err
	}
	ticket := base64.RawURLEncoding.EncodeToString(buf)
	now := time.Now()

	ticketMu.Lock()
	// Limpieza oportuna de tickets expirados para evitar crecimiento de memoria
	for k, v := range ticketStore {
		if now.After(v.expiresAt) {
			delete(ticketStore, k)
		}
	}
	ticketStore[ticket] = wsTicketEntry{
		claims:    claims,
		expiresAt: now.Add(wsTicketTTL),
	}
	ticketMu.Unlock()

	return ticket, int(wsTicketTTL.Seconds()), nil
}

// ConsumeTicket valida y elimina atómicamente un ticket WebSocket (uso único).
func ConsumeTicket(ticket string) (WSTicketClaims, bool) {
	if ticket == "" {
		return WSTicketClaims{}, false
	}

	now := time.Now()
	ticketMu.Lock()
	entry, ok := ticketStore[ticket]
	if ok {
		delete(ticketStore, ticket)
	}
	ticketMu.Unlock()

	if !ok || now.After(entry.expiresAt) {
		return WSTicketClaims{}, false
	}
	return entry.claims, true
}
