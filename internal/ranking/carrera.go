package ranking

const temporadasAnterioresEnHistorico = 2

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
