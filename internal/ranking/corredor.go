package ranking

import "fmt"

type Corredor struct {
	nombre     Nombre
	resultados map[participacion]Resultado
}

type participacion struct {
	carrera   Carrera
	temporada int
}

func (c *Corredor) anotar(carrera Carrera, temporada int, resultado Resultado) error {
	clave := participacion{carrera: carrera, temporada: temporada}

	anterior, yaEstaba := c.resultados[clave]
	seContradice := yaEstaba && anterior != resultado
	if seContradice {
		return ResultadosDistintosError{Corredor: c.nombre, Carrera: carrera, Temporada: temporada}
	}

	c.resultados[clave] = resultado

	return nil
}

const temporadasAnteriores = 2

func (c *Corredor) puntosEn(carrera Carrera, temporadaEnCurso int) (int, bool) {
	puntos, laCorrio := 0, false

	for temporada := temporadaEnCurso - temporadasAnteriores; temporada <= temporadaEnCurso; temporada++ {
		resultado, corrio := c.resultados[participacion{carrera: carrera, temporada: temporada}]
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
	Carrera   Carrera
	Temporada int
}

func (e ResultadosDistintosError) Error() string {
	return fmt.Sprintf("%s, %s tiene dos resultados distintos en %q en %d",
		e.Corredor.apellidos, e.Corredor.nombre, e.Carrera.nombre, e.Temporada)
}
