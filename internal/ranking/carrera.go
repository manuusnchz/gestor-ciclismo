package ranking

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

const temporadasAnterioresEnHistorico = 2

var (
	filaDelRanking   = regexp.MustCompile(`(?s)<tr>(.*?)</tr>`)
	nombreDeLaFila   = regexp.MustCompile(`(?s)<a class="font-size-18">(.*?)</a>`)
	celdaDeUnaPrueba = regexp.MustCompile(`(?s)title="([^"]*)">(.*?)</p>`)
)

type PuntosNoNumericosError struct {
	Texto string
}

func (e PuntosNoNumericosError) Error() string {
	return fmt.Sprintf("los puntos no son un número: %q", e.Texto)
}

type Carrera struct {
	Nombre    string
	Ediciones map[int]Edicion
}

func NewCarrera(nombre string, paginasPorTemporada map[int]string) (Carrera, error) {
	carrera := Carrera{Nombre: nombre, Ediciones: make(map[int]Edicion)}

	for temporada, pagina := range paginasPorTemporada {
		edicion, err := edicionDeLaPagina(nombre, pagina)
		if err != nil {
			return Carrera{}, err
		}

		if len(edicion.Resultados) > 0 {
			carrera.Ediciones[temporada] = edicion
		}
	}

	return carrera, nil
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

		corredor, err := NombreDelRanking(html.UnescapeString(textoDelNombre[1]))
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

	return ResultadoParticipo(puntos)
}

func (c Carrera) Historico(corredor Nombre, temporadaEnCurso int) map[int]Resultado {
	historico := make(map[int]Resultado)

	for temporada := temporadaEnCurso - temporadasAnterioresEnHistorico; temporada <= temporadaEnCurso; temporada++ {
		edicion, seCorrio := c.Ediciones[temporada]
		if !seCorrio {
			continue
		}

		resultado, participo := edicion.Resultados[corredor]
		if !participo {
			resultado = ResultadoNoParticipo()
		}

		historico[temporada] = resultado
	}

	return historico
}
