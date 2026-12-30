package api

import (
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestStatus(t *testing.T) {
	respuesta := httptest.NewRecorder()

	NewAPI(nil, slog.New(slog.DiscardHandler)).ServeHTTP(respuesta, httptest.NewRequest("GET", "/status", nil))

	if respuesta.Code != 200 {
		t.Errorf("GET /status = %d, want 200", respuesta.Code)
	}
}
