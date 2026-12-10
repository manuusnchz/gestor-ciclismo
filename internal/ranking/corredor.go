package ranking

type Corredor map[string]map[int]int

func (c Corredor) anotar(carrera string, temporada int, puntos int) {
	temporadas, yaLaHabiaCorrido := c[carrera]
	if !yaLaHabiaCorrido {
		temporadas = make(map[int]int)
		c[carrera] = temporadas
	}

	temporadas[temporada] = puntos
}

const temporadasAnteriores = 2

func (c Corredor) puntosEn(carrera string, temporadaEnCurso int) (int, bool) {
	puntos, laCorrio := 0, false

	for temporada := temporadaEnCurso - temporadasAnteriores; temporada <= temporadaEnCurso; temporada++ {
		puntosDeLaTemporada, corrio := c[carrera][temporada]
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
