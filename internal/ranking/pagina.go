package ranking

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	filaDelRanking    = regexp.MustCompile(`(?s)<tr>(.*?)</tr>`)
	nombreDeLaFila    = regexp.MustCompile(`(?s)<a class="font-size-18">(.*?)</a>`)
	celdaDeUnaCarrera = regexp.MustCompile(`(?s)title="([^"]*)">(.*?)</p>`)
)

type filaDeCorredor struct {
	corredor string
	celdas   []celdaDeCarrera
}

type celdaDeCarrera struct {
	carrera   string
	contenido string
}

func (c celdaDeCarrera) estaVacia() bool {
	return strings.TrimSpace(c.contenido) == ""
}

func filasDeLaPagina(pagina string) (filas []filaDeCorredor, sinCorredor int) {
	for _, fila := range filaDelRanking.FindAllStringSubmatch(pagina, -1) {
		corredor := nombreDeLaFila.FindStringSubmatch(fila[1])
		if corredor == nil {
			sinCorredor++
			continue
		}

		filas = append(filas, filaDeCorredor{
			corredor: corredor[1],
			celdas:   celdasDeLaFila(fila[1]),
		})
	}

	return filas, sinCorredor
}

func celdasDeLaFila(fila string) []celdaDeCarrera {
	var celdas []celdaDeCarrera

	for _, celda := range celdaDeUnaCarrera.FindAllStringSubmatch(fila, -1) {
		celdas = append(celdas, celdaDeCarrera{carrera: celda[1], contenido: celda[2]})
	}

	return celdas
}

func puntosDeLaCelda(contenido string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(contenido))
}
