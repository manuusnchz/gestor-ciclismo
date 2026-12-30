package api

import (
	"log/slog"
	"net/http"

	"github.com/nottechdm/notnet/pkg/notnet"

	"github.com/manuusnchz/gestor-ciclismo/internal/configuracion"
)

func NewAPI(configuracion configuracion.Configuracion, registro *slog.Logger) http.Handler {
	api := notnet.New(nil)

	api.GET("/status", func(_ *notnet.Request, respuesta *notnet.Response) error {
		registro.Info("consulta de estado", "temporadas configuradas", len(configuracion))

		return respuesta.JSON(http.StatusOK, "ok")
	})

	return api
}
