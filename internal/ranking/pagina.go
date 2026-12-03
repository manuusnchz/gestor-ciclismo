package ranking

import (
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

// filaDeCorredor es una fila del ranking: el corredor tal como aparece escrito y sus celdas, una por carrera.
type filaDeCorredor struct {
	corredor string
	celdas   []celdaDeCarrera
}

// celdaDeCarrera es la celda de una carrera en una fila del ranking: el nombre de la carrera y lo que pone dentro.
type celdaDeCarrera struct {
	carrera   string
	contenido string
}

// estaVacia indica si la celda está en blanco, es decir, si el corredor no corrió esa carrera.
func (c celdaDeCarrera) estaVacia() bool {
	return strings.TrimSpace(c.contenido) == ""
}

// filasDeLaPagina lee del HTML del ranking la fila de cada corredor con sus celdas.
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

// celdasDeLaFila lee las celdas de una fila del ranking, cada una con el nombre de su carrera.
func celdasDeLaFila(fila string) []celdaDeCarrera {
	var celdas []celdaDeCarrera

	for _, celda := range celdaDeUnaCarrera.FindAllStringSubmatch(fila, -1) {
		celdas = append(celdas, celdaDeCarrera{carrera: html.UnescapeString(celda[1]), contenido: celda[2]})
	}

	return celdas
}

// nombreDelRanking saca el nombre y los apellidos del corredor tal como los escribe el ranking, sin la comunidad entre paréntesis; da error si falta alguno de los dos.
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

// normalizar deja el texto en mayúsculas, sin tildes y sin espacios repetidos, para que el mismo corredor se escriba siempre igual.
func normalizar(texto string) string {
	sinEspaciosRepetidos := strings.Join(strings.Fields(texto), " ")

	return sinTildes.Replace(strings.ToUpper(sinEspaciosRepetidos))
}

// resultadoDeLaCelda convierte lo que pone la celda de una carrera que el corredor corrió en su resultado.
func resultadoDeLaCelda(contenido string) (Resultado, error) {
	texto := strings.TrimSpace(contenido)

	puntos, err := strconv.Atoi(texto)
	if err != nil {
		return Resultado{}, PuntosNoNumericosError{Texto: texto}
	}

	return Resultado{puntos: puntos}, nil
}
