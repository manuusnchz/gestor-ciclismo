package ranking

const penalizacionPorNoPuntuar = 5

// Resultado son los puntos que sacó un corredor en una carrera en la que participó.
type Resultado struct {
	puntos int
}

// puntosQueSuma devuelve lo que aporta el resultado al rendimiento del corredor: un 0 resta, una sanción no cuenta y el resto suma sus puntos.
func (r Resultado) puntosQueSuma() int {
	switch {
	case r.puntos == 0:
		return -penalizacionPorNoPuntuar
	case r.esSancion():
		return 0
	default:
		return r.puntos
	}
}

// esSancion indica si los puntos son una sanción de la RFEC (puntos negativos), que no dice nada del rendimiento del corredor en la carrera.
func (r Resultado) esSancion() bool {
	return r.puntos < 0
}
