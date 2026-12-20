package configuracion

import (
	"log/slog"
	"testing"
)

func TestNewConfiguracionLeeElEntorno(t *testing.T) {
	t.Setenv(clavePaginas, `{"2026": "https://entorno"}`)

	configuracion, err := NewConfiguracion(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("NewConfiguracion() error: %v", err)
	}

	if got := configuracion[2026]; got != "https://entorno" {
		t.Errorf("página de 2026 = %q, want %q", got, "https://entorno")
	}
}
