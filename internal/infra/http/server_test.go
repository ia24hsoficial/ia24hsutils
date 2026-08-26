package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ia24hsoficial/ia24hsutils/internal/infra/config"
)

func TestServer_HealthRoute(t *testing.T) {
	cfg := &config.Config{
		Port:        "8081",
		ChatwootURL: "https://plataforma.ia24hs.com.br",
	}

	server := NewServer(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	server.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}
