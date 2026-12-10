package ranking

import "fmt"

type Corredor struct {
	nombre     Nombre
	resultados map[string]map[int]int
}

func (c *Corredor) anotar(carrera string, temporada int, puntos int) error {
	temporadas, yaLaHabiaCorrido := c.resultados[carrera]
	if !yaLaHabiaCorrido {
		temporadas = make(map[int]int)
		c.resultados[carrera] = temporadas
	}

	anterior, yaEstaba := temporadas[temporada]
	seContradice := yaEstaba && anterior != puntos
	if seContradice {
		return ResultadosDistintosError{Corredor: c.nombre, Carrera: carrera, Temporada: temporada}
	}

	temporadas[temporada] = puntos

	return nil
}

const temporadasAnteriores = 2

func (c *Corredor) puntosEn(carrera string, temporadaEnCurso int) (int, bool) {
	puntos, laCorrio := 0, false

	for temporada := temporadaEnCurso - temporadasAnteriores; temporada <= temporadaEnCurso; temporada++ {
		puntosDeLaTemporada, corrio := c.resultados[carrera][temporada]
		if !corrio {
			continue
		}

		puntos += puntosQueSuma(puntosDeLaTemporada)
		laCorrio = true
	}

	return puntos, laCorrio
}

const penalizacionPorNoPuntuar = 5

func puntosQueSuma(puntos int) int {
	switch {
	case puntos == 0:
		return -penalizacionPorNoPuntuar
	case puntos < 0:
		return 0
	default:
		return puntos
	}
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
