package ranking

import (
	"fmt"
	"html"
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

func filasDeLaPagina(pagina string) []filaDeCorredor {
	var filas []filaDeCorredor

	for _, fila := range filaDelRanking.FindAllStringSubmatch(pagina, -1) {
		corredor := nombreDeLaFila.FindStringSubmatch(fila[1])
		if corredor == nil {
			continue
		}

		filas = append(filas, filaDeCorredor{
			corredor: html.UnescapeString(corredor[1]),
			celdas:   celdasDeLaFila(fila[1]),
		})
	}

	return filas
}

func celdasDeLaFila(fila string) []celdaDeCarrera {
	var celdas []celdaDeCarrera

	for _, celda := range celdaDeUnaCarrera.FindAllStringSubmatch(fila, -1) {
		celdas = append(celdas, celdaDeCarrera{carrera: html.UnescapeString(celda[1]), contenido: celda[2]})
	}

	return celdas
}

func resultadoDeLaCelda(contenido string) (Resultado, error) {
	texto := strings.TrimSpace(contenido)

	puntos, err := strconv.Atoi(texto)
	if err != nil {
		return Resultado{}, PuntosNoNumericosError{Texto: texto}
	}

	return Resultado{puntos: puntos}, nil
}

type PuntosNoNumericosError struct {
	Texto string
}

func (e PuntosNoNumericosError) Error() string {
	return fmt.Sprintf("los puntos no son un número: %q", e.Texto)
}
