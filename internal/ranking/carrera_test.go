package ranking

import "testing"

const temporadaEnCurso = 2026

func nombreDelRanking(t *testing.T, texto string) Nombre {
	t.Helper()

	nombre, err := NombreDelRanking(texto)
	if err != nil {
		t.Fatalf("NombreDelRanking(%q) error: %v", texto, err)
	}

	return nombre
}

func resultadoParticipo(t *testing.T, puntos int) Resultado {
	t.Helper()

	resultado, err := ResultadoParticipo(puntos)
	if err != nil {
		t.Fatalf("ResultadoParticipo(%d) error: %v", puntos, err)
	}

	return resultado
}

func carreraDeEjemplo(t *testing.T, corredor Nombre) Carrera {
	t.Helper()

	return Carrera{
		Nombre: "Clásica de ejemplo",
		Ediciones: map[int]Edicion{
			2023: {Resultados: map[Nombre]Resultado{corredor: resultadoParticipo(t, 30)}},
			2024: {Resultados: map[Nombre]Resultado{corredor: resultadoParticipo(t, 0)}},
			2026: {Resultados: map[Nombre]Resultado{}},
		},
	}
}

func TestHistoricoNoIncluyeEdicionesDeHaceTresTemporadas(t *testing.T) {
	corredor := nombreDelRanking(t, "GARCIA LOPEZ, JUAN (SUB-23) (AND)")
	carrera := carreraDeEjemplo(t, corredor)

	historico := carrera.Historico(corredor, temporadaEnCurso)

	if resultado, esta := historico[2023]; esta {
		t.Errorf("Historico(%d)[2023] = %v, want sin la temporada 2023", temporadaEnCurso, resultado)
	}
}

func TestHistoricoTemporadaSinEdicion(t *testing.T) {
	corredor := nombreDelRanking(t, "GARCIA LOPEZ, JUAN (SUB-23) (AND)")
	carrera := carreraDeEjemplo(t, corredor)

	historico := carrera.Historico(corredor, temporadaEnCurso)

	if resultado, esta := historico[2025]; esta {
		t.Errorf("Historico(%d)[2025] = %v, want sin edición", temporadaEnCurso, resultado)
	}
}

func TestHistoricoCorredorQueNoEstaEnLaTablaNoParticipo(t *testing.T) {
	corredor := nombreDelRanking(t, "GARCIA LOPEZ, JUAN (SUB-23) (AND)")
	carrera := carreraDeEjemplo(t, corredor)

	historico := carrera.Historico(corredor, temporadaEnCurso)

	resultado, esta := historico[temporadaEnCurso]
	if !esta {
		t.Fatalf("Historico(%d) sin la temporada %d, want con edición", temporadaEnCurso, temporadaEnCurso)
	}
	if resultado != ResultadoNoParticipo() {
		t.Errorf("Historico(%d)[%d] = %v, want %v", temporadaEnCurso, temporadaEnCurso, resultado, ResultadoNoParticipo())
	}
}

func TestHistoricoDistingueNoParticipoDeCeroPuntos(t *testing.T) {
	corredor := nombreDelRanking(t, "GARCIA LOPEZ, JUAN (SUB-23) (AND)")
	carrera := carreraDeEjemplo(t, corredor)

	historico := carrera.Historico(corredor, temporadaEnCurso)

	resultado, esta := historico[2024]
	if !esta {
		t.Fatalf("Historico(%d) sin la temporada 2024, want con edición", temporadaEnCurso)
	}
	if resultado == ResultadoNoParticipo() {
		t.Errorf("Historico(%d)[2024] = %v, want participó con 0 puntos", temporadaEnCurso, resultado)
	}
	if want := resultadoParticipo(t, 0); resultado != want {
		t.Errorf("Historico(%d)[2024] = %v, want %v", temporadaEnCurso, resultado, want)
	}
}
