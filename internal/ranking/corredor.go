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

	anterior, yaEstaba := c.resultados[clave]
	if yaEstaba && anterior != resultado {
		return ResultadosDistintosError{Corredor: c.nombre, Carrera: carrera, Temporada: temporada}
	}

	c.resultados[clave] = resultado

	return nil
}
