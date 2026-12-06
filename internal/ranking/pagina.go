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
	sinTildes         = strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U")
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

func nombreDelRanking(texto string) (Nombre, error) {
	sinParentesis, _, _ := strings.Cut(texto, "(")
	apellidos, nombre, _ := strings.Cut(sinParentesis, ",")
	nombre, apellidos = normalizar(nombre), normalizar(apellidos)

	if nombre == "" {
		return Nombre{}, NombreInvalidoError{Motivo: "falta el nombre"}
	}

	if apellidos == "" {
		return Nombre{}, NombreInvalidoError{Motivo: "faltan los apellidos"}
	}

	return Nombre{nombre: nombre, apellidos: apellidos}, nil
}

func normalizar(texto string) string {
	sinEspaciosRepetidos := strings.Join(strings.Fields(texto), " ")

	return sinTildes.Replace(strings.ToUpper(sinEspaciosRepetidos))
}

func resultadoDeLaCelda(contenido string) (Resultado, error) {
	texto := strings.TrimSpace(contenido)

	puntos, err := strconv.Atoi(texto)
	if err != nil {
		return Resultado{}, PuntosNoNumericosError{Texto: texto}
	}

	return Resultado{puntos: puntos}, nil
}

type NombreInvalidoError struct {
	Motivo string
}

func (e NombreInvalidoError) Error() string {
	return fmt.Sprintf("nombre inválido: %s", e.Motivo)
}

type PuntosNoNumericosError struct {
	Texto string
}

func (e PuntosNoNumericosError) Error() string {
	return fmt.Sprintf("los puntos no son un número: %q", e.Texto)
}
