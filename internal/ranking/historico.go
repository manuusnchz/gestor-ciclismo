package ranking

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

type Historico struct {
	corredoresPorNombre map[string]Corredor
	registro            *slog.Logger
}

func NewHistorico(paginasPorTemporada map[int]string, registro *slog.Logger) (Historico, error) {
	historico := Historico{corredoresPorNombre: make(map[string]Corredor), registro: registro}

	for temporada, pagina := range paginasPorTemporada {
		if err := historico.anotarPagina(temporada, pagina); err != nil {
			registro.Error("no se puede cargar la temporada", "error", err)
			return Historico{}, err
		}
	}

	return historico, nil
}

func (h *Historico) anotarPagina(temporada int, pagina string) error {
	filas, sinCorredor := filasDeLaPagina(pagina)

	for _, fila := range filas {
		if err := h.anotarFila(temporada, fila); err != nil {
			return err
		}
	}

	h.registro.Info("temporada cargada", "temporada", temporada, "filas", len(filas), "filas sin corredor", sinCorredor)

	return nil
}

func (h *Historico) anotarFila(temporada int, fila filaDeCorredor) error {
	nombre := nombreDelRanking(fila.corredor)

	corredor := h.corredorLlamado(nombre)

	for _, celda := range fila.celdas {
		if err := anotarCelda(corredor, temporada, celda); err != nil {
			return fmt.Errorf("temporada %d, corredor %q, carrera %q: %w", temporada, fila.corredor, celda.carrera, err)
		}
	}

	return nil
}

func (h *Historico) corredorLlamado(nombre string) Corredor {
	corredor, yaEstaba := h.corredoresPorNombre[nombre]
	if !yaEstaba {
		corredor = make(Corredor)
		h.corredoresPorNombre[nombre] = corredor
	}

	return corredor
}

func anotarCelda(corredor Corredor, temporada int, celda celdaDeCarrera) error {
	if celda.estaVacia() {
		return nil
	}

	carrera := strings.TrimSpace(celda.carrera)

	puntos, err := puntosDeLaCelda(celda.contenido)
	if err != nil {
		return err
	}

	corredor.anotar(carrera, temporada, puntos)

	return nil
}

type Puntuacion struct {
	corredor string
	puntos   int
}

func (h *Historico) PuntuacionesEn(nombreDeLaCarrera string, temporadaEnCurso int) []Puntuacion {
	var puntuaciones []Puntuacion

	for nombre, corredor := range h.corredoresPorNombre {
		puntos, laCorrio := corredor.puntosEn(nombreDeLaCarrera, temporadaEnCurso)
		if laCorrio {
			puntuaciones = append(puntuaciones, Puntuacion{corredor: nombre, puntos: puntos})
		}
	}

	slices.SortFunc(puntuaciones, Puntuacion.deMasAMenosPuntos)

	return puntuaciones
}

func (p Puntuacion) deMasAMenosPuntos(otra Puntuacion) int {
	return cmp.Or(
		cmp.Compare(otra.puntos, p.puntos),
		cmp.Compare(p.corredor, otra.corredor),
	)
}
