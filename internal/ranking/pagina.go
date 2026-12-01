package ranking

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	filaDelRanking   = regexp.MustCompile(`(?s)<tr>(.*?)</tr>`)
	nombreDeLaFila   = regexp.MustCompile(`(?s)<a class="font-size-18">(.*?)</a>`)
	celdaDeUnaPrueba = regexp.MustCompile(`(?s)title="([^"]*)">(.*?)</p>`)
	sinTildes        = strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U")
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

func edicionDeLaPagina(prueba string, pagina string) (Edicion, error) {
	edicion := Edicion{Resultados: make(map[Nombre]Resultado)}

	for _, fila := range filaDelRanking.FindAllStringSubmatch(pagina, -1) {
		textoDelNombre := nombreDeLaFila.FindStringSubmatch(fila[1])
		if textoDelNombre == nil {
			continue
		}

		contenido, estaLaPrueba := celdaDeLaPrueba(fila[1], prueba)
		if !estaLaPrueba {
			continue
		}

		corredor, err := nombreDelRanking(html.UnescapeString(textoDelNombre[1]))
		if err != nil {
			return Edicion{}, err
		}

		resultado, err := resultadoDeLaCelda(contenido)
		if err != nil {
			return Edicion{}, err
		}

		edicion.Resultados[corredor] = resultado
	}

	return edicion, nil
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

func celdaDeLaPrueba(fila string, prueba string) (string, bool) {
	for _, celda := range celdaDeUnaPrueba.FindAllStringSubmatch(fila, -1) {
		if strings.TrimSpace(html.UnescapeString(celda[1])) == prueba {
			return celda[2], true
		}
	}

	return "", false
}

func resultadoDeLaCelda(contenido string) (Resultado, error) {
	texto := strings.TrimSpace(contenido)
	if texto == "" {
		return ResultadoNoParticipo(), nil
	}

	puntos, err := strconv.Atoi(texto)
	if err != nil {
		return Resultado{}, PuntosNoNumericosError{Texto: texto}
	}

	if puntos < 0 {
		return Resultado{}, ErrorPuntosNegativos{Valor: puntos}
	}

	return Resultado{participo: true, puntos: puntos}, nil
}
