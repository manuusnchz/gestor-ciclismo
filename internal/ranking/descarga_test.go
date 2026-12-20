package ranking

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/manuusnchz/gestor-ciclismo/internal/configuracion"
)

func TestDescargarHistoricoRegistraLoQuePasa(t *testing.T) {
	web := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer web.Close()

	for fichero, want := range map[string]string{
		"ranking-2026.html": "temporada cargada",
		"no-existe.html":    "no se puede descargar la página",
	} {
		t.Run(fichero, func(t *testing.T) {
			var registros strings.Builder

			DescargarHistorico(
				configuracion.Configuracion{2026: web.URL + "/" + fichero},
				slog.New(slog.NewTextHandler(&registros, nil)),
			)

			if !strings.Contains(registros.String(), want) {
				t.Errorf("registros = %q, want %q", registros.String(), want)
			}
		})
	}
}
