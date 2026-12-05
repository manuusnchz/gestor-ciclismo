package ranking

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	temporadaEnCurso = 2026
	trofeoGuerrita   = "TROFEO GUERRITA -MEMORIAL JUAN ROMERO Y DIEGO SANCHEZ-"
)

func paginaDelRanking(t *testing.T, fichero string) string {
	t.Helper()

	ruta := filepath.Join("testdata", fichero)

	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error: %v", ruta, err)
	}

	return string(contenido)
}

func puntuacionesDe(t *testing.T, nombreDeLaCarrera string) []Puntuacion {
	t.Helper()

	historico, err := NewHistorico(map[int]string{
		2024: paginaDelRanking(t, "ranking-2024.html"),
		2025: paginaDelRanking(t, "ranking-2025.html"),
		2026: paginaDelRanking(t, "ranking-2026.html"),
	})
	if err != nil {
		t.Fatalf("NewHistorico() error: %v", err)
	}

	carrera, err := NewCarrera(nombreDeLaCarrera)
	if err != nil {
		t.Fatalf("NewCarrera(%q) error: %v", nombreDeLaCarrera, err)
	}

	return historico.PuntuacionesEn(carrera, temporadaEnCurso)
}

func TestPuntuacionesEnOrdenaDeMasAMenosPuntosYLosEmpatesPorOrdenAlfabetico(t *testing.T) {
	puntuaciones := puntuacionesDe(t, trofeoGuerrita)

	for i := 1; i < len(puntuaciones); i++ {
		anterior, siguiente := puntuaciones[i-1], puntuaciones[i]

		if anterior.puntos < siguiente.puntos {
			t.Errorf("%v va antes que %v con menos puntos", anterior, siguiente)
		}

		if anterior.puntos == siguiente.puntos && anterior.corredor.apellidos > siguiente.corredor.apellidos {
			t.Errorf("%v va antes que %v con los mismos puntos y sin seguir el orden alfabético", anterior, siguiente)
		}
	}
}

func TestPuntuacionesEnSumaLaTemporadaEnCursoYLasDosAnteriores(t *testing.T) {
	puntuaciones := puntuacionesDe(t, trofeoGuerrita)

	casos := []struct {
		caso     string
		corredor string
		puntos   int
	}{
		{caso: "la celda vacía no suma", corredor: "CEPA SERVER, DANIEL (SUB-23) (VLC)", puntos: 240},
		{caso: "un 0 resta 5", corredor: "DIAZ TOMAS, DARIO (SUB-23) (MUR)", puntos: 45},
		{caso: "cambia de comunidad y suma como un solo corredor", corredor: "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)", puntos: 40},
	}

	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			nombre, err := nombreDelRanking(c.corredor)
			if err != nil {
				t.Fatalf("nombreDelRanking(%q) error: %v", c.corredor, err)
			}

			i := slices.IndexFunc(puntuaciones, func(p Puntuacion) bool { return p.corredor == nombre })
			if i == -1 {
				t.Fatalf("%q no sale en las puntuaciones", c.corredor)
			}

			if got := puntuaciones[i].puntos; got != c.puntos {
				t.Errorf("puntos de %q = %d, want %d", c.corredor, got, c.puntos)
			}
		})
	}
}

func TestNoParticipa(t *testing.T) {
	const corredor = "BRA CASANUEVA, TIRSO (SUB-23) (CAN)"

	nombre, err := nombreDelRanking(corredor)
	if err != nil {
		t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
	}

	puntuaciones := puntuacionesDe(t, trofeoGuerrita)

	if slices.ContainsFunc(puntuaciones, func(p Puntuacion) bool { return p.corredor == nombre }) {
		t.Errorf("%q sale en las puntuaciones sin haber corrido la carrera", corredor)
	}
}

func TestSancionado(t *testing.T) {
	const (
		corredor   = "ALMADA, JONATHAN (SUB-23)"
		laNocturna = "LA NOCTURNA 2025"
	)

	historico, err := NewHistorico(map[int]string{
		2025: paginaDelRanking(t, "ranking-2025-puntos-negativos.html"),
	})
	if err != nil {
		t.Fatalf("NewHistorico() error: %v", err)
	}

	carrera, err := NewCarrera(laNocturna)
	if err != nil {
		t.Fatalf("NewCarrera(%q) error: %v", laNocturna, err)
	}

	nombre, err := nombreDelRanking(corredor)
	if err != nil {
		t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
	}

	puntuaciones := historico.PuntuacionesEn(carrera, temporadaEnCurso)

	i := slices.IndexFunc(puntuaciones, func(p Puntuacion) bool { return p.corredor == nombre })
	if i == -1 {
		t.Fatalf("%q no sale en las puntuaciones aunque corrió la carrera", corredor)
	}

	if got := puntuaciones[i].puntos; got != 0 {
		t.Errorf("puntos de %q = %d, want 0", corredor, got)
	}
}

func TestPuntosNoNumericos(t *testing.T) {
	_, err := NewHistorico(map[int]string{
		2025: paginaDelRanking(t, "ranking-2025-puntos-no-numericos.html"),
	})

	var puntosNoNumericos PuntosNoNumericosError
	if !errors.As(err, &puntosNoNumericos) {
		t.Fatalf("NewHistorico() error = %v, want PuntosNoNumericosError", err)
	}

	if want := "abc"; puntosNoNumericos.Texto != want {
		t.Errorf("PuntosNoNumericosError.Texto = %q, want %q", puntosNoNumericos.Texto, want)
	}
}

func TestResultadosDistintos(t *testing.T) {
	const (
		corredor     = "ALMADA, JONATHAN (SUB-23)"
		cidadeDeVigo = "LI GRAN PREMIO CICLISTA CIDADE DE VIGO - JORNADA 1"
	)

	_, err := NewHistorico(map[int]string{
		2025: paginaDelRanking(t, "ranking-2025-resultados-distintos.html"),
	})

	var resultadosDistintos ResultadosDistintosError
	if !errors.As(err, &resultadosDistintos) {
		t.Fatalf("NewHistorico() error = %v, want ResultadosDistintosError", err)
	}

	nombre, err := nombreDelRanking(corredor)
	if err != nil {
		t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
	}

	carrera, err := NewCarrera(cidadeDeVigo)
	if err != nil {
		t.Fatalf("NewCarrera(%q) error: %v", cidadeDeVigo, err)
	}

	want := ResultadosDistintosError{Corredor: nombre, Carrera: carrera, Temporada: 2025}
	if resultadosDistintos != want {
		t.Errorf("ResultadosDistintosError = %+v, want %+v", resultadosDistintos, want)
	}
}

func TestCarreraSinNombre(t *testing.T) {
	_, err := NewHistorico(map[int]string{
		2025: paginaDelRanking(t, "ranking-2025-carrera-sin-nombre.html"),
	})

	var carreraSinNombre CarreraSinNombreError
	if !errors.As(err, &carreraSinNombre) {
		t.Fatalf("NewHistorico() error = %v, want CarreraSinNombreError", err)
	}
}

func TestCambiaDeNombre(t *testing.T) {
	const (
		bidasoa2026 = "52. BIDASOA ITZULIA 2026"
		corredor    = "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)"
	)

	nombre, err := nombreDelRanking(corredor)
	if err != nil {
		t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
	}

	puntuaciones := puntuacionesDe(t, bidasoa2026)

	if len(puntuaciones) != 1 || puntuaciones[0].corredor != nombre {
		t.Fatalf("puntuaciones de %q = %v, want solo %q", bidasoa2026, puntuaciones, corredor)
	}

	if got := puntuaciones[0].puntos; got != -penalizacionPorNoPuntuar {
		t.Errorf("puntos de %q = %d, want %d", corredor, got, -penalizacionPorNoPuntuar)
	}
}
