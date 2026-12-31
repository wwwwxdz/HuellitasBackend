package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type stubDBPinger struct{ err error }

func (s stubDBPinger) PingContext(_ context.Context) error { return s.err }

type stubIAPinger struct {
	configured bool
	err        error
}

func (s stubIAPinger) IsConfigured() bool           { return s.configured }
func (s stubIAPinger) Ping(_ context.Context) error { return s.err }

func performHealthRequest(h *HealthHandler) (*httptest.ResponseRecorder, map[string]interface{}) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", h.Check)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	var body map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w, body
}

func TestHealthHandler_OK(t *testing.T) {
	w, body := performHealthRequest(NewHealthHandler(stubDBPinger{}, stubIAPinger{configured: true}))
	if w.Code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("esperaba 200 ok, got %d %+v", w.Code, body)
	}
}

func TestHealthHandler_DegradedWhenIADown(t *testing.T) {
	w, body := performHealthRequest(NewHealthHandler(stubDBPinger{}, stubIAPinger{configured: true, err: errors.New("timeout")}))
	if w.Code != http.StatusOK || body["status"] != "degraded" {
		t.Fatalf("esperaba 200 degraded, got %d %+v", w.Code, body)
	}
}

func TestHealthHandler_503WhenDBDown(t *testing.T) {
	w, body := performHealthRequest(NewHealthHandler(stubDBPinger{err: errors.New("conn refused")}, stubIAPinger{configured: true}))
	if w.Code != http.StatusServiceUnavailable || body["status"] != "error" {
		t.Fatalf("esperaba 503 error, got %d %+v", w.Code, body)
	}
}
