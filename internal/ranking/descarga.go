package ranking

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/manuusnchz/gestor-ciclismo/internal/configuracion"
)

func DescargarHistorico(configuracion configuracion.Configuracion, registro *slog.Logger) (Historico, error) {
	paginas := make(map[int]string)

	for temporada, direccion := range configuracion {
		pagina, err := descargarPagina(direccion)
		if err != nil {
			registro.Error("no se puede descargar la página", "temporada", temporada, "error", err)
			return Historico{}, err
		}

		paginas[temporada] = pagina
	}

	return NewHistorico(paginas, registro)
}

func descargarPagina(direccion string) (string, error) {
	respuesta, err := http.Get(direccion)
	if err != nil {
		return "", err
	}
	defer respuesta.Body.Close()

	if respuesta.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s responde %s", direccion, respuesta.Status)
	}

	pagina, err := io.ReadAll(respuesta.Body)

	return string(pagina), err
}
