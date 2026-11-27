package ranking

const temporadasAnterioresEnHistorico = 2

type Carrera struct {
	Nombre    string
	Ediciones map[int]Edicion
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
