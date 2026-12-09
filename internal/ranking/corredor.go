package ranking

import "fmt"

type Corredor struct {
	nombre     Nombre
	resultados map[string]map[int]Resultado
}

func (c *Corredor) anotar(carrera string, temporada int, resultado Resultado) error {
	temporadas, yaLaHabiaCorrido := c.resultados[carrera]
	if !yaLaHabiaCorrido {
		temporadas = make(map[int]Resultado)
		c.resultados[carrera] = temporadas
	}

	anterior, yaEstaba := temporadas[temporada]
	seContradice := yaEstaba && anterior != resultado
	if seContradice {
		return ResultadosDistintosError{Corredor: c.nombre, Carrera: carrera, Temporada: temporada}
	}

	temporadas[temporada] = resultado

	return nil
}

const temporadasAnteriores = 2

func (c *Corredor) puntosEn(carrera string, temporadaEnCurso int) (int, bool) {
	puntos, laCorrio := 0, false

	for temporada := temporadaEnCurso - temporadasAnteriores; temporada <= temporadaEnCurso; temporada++ {
		resultado, corrio := c.resultados[carrera][temporada]
		if !corrio {
			continue
		}

		puntos += resultado.puntosQueSuma()
		laCorrio = true
	}

	return puntos, laCorrio
}

type ResultadosDistintosError struct {
	Corredor  Nombre
	Carrera   string
	Temporada int
}

func (e ResultadosDistintosError) Error() string {
	return fmt.Sprintf("%s, %s tiene dos resultados distintos en %q en %d",
		e.Corredor.apellidos, e.Corredor.nombre, e.Carrera, e.Temporada)
}
