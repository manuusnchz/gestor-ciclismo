package ranking

// Corredor es un corredor del ranking con los resultados que ha sacado en cada carrera y temporada que ha corrido.
type Corredor struct {
	nombre     Nombre
	resultados map[participacion]Resultado
}

type participacion struct {
	carrera   Carrera
	temporada int
}

// anotar añade al corredor su resultado en una carrera y temporada; si ya tenía otro distinto, los datos se contradicen y es un error.
func (c *Corredor) anotar(carrera Carrera, temporada int, resultado Resultado) error {
	clave := participacion{carrera: carrera, temporada: temporada}

	// La página del ranking trae la tabla dos veces, así que el mismo resultado repetido no es un error; uno distinto sí.
	anterior, yaEstaba := c.resultados[clave]
	seContradice := yaEstaba && anterior != resultado
	if seContradice {
		return ResultadosDistintosError{Corredor: c.nombre, Carrera: carrera, Temporada: temporada}
	}

	c.resultados[clave] = resultado

	return nil
}

const temporadasAnteriores = 2

// puntosEn devuelve lo que ha sumado el corredor en una carrera entre la temporada en curso y las dos anteriores, y si la ha corrido alguna vez en ellas.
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
