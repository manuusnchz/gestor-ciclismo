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

	puntuaciones, err := historico.PuntuacionesEn(nombreDeLaCarrera, temporadaEnCurso)
	if err != nil {
		t.Fatalf("PuntuacionesEn(%q) error: %v", nombreDeLaCarrera, err)
	}

	return puntuaciones

}

func TestPuntuacionesEnOrdenaDeMasAMenosPuntosYLosEmpatesPorOrdenAlfabetico(t *testing.T) {
	want := []string{
		"CEPA SERVER, DANIEL (SUB-23) (VLC)",
		"DIAZ TOMAS, DARIO (SUB-23) (MUR)",
		"CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
		"CROZZOLO, FABRIZIO GERMAN (SUB-23) (CYL)",
		"GRANADOS BONILLA, ALEJANDRO (SUB-23) (GAL)",
	}

	puntuaciones := puntuacionesDe(t, trofeoGuerrita)

	if len(puntuaciones) != len(want) {
		t.Fatalf("puntuaciones de %q = %v, want %d corredores", trofeoGuerrita, puntuaciones, len(want))
	}

	for i, corredor := range want {
		nombre, err := nombreDelRanking(corredor)
		if err != nil {
			t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
		}

		if puntuaciones[i].corredor != nombre {
			t.Errorf("puesto %d = %v, want %q", i+1, puntuaciones[i].corredor, corredor)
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

	nombre, err := nombreDelRanking(corredor)
	if err != nil {
		t.Fatalf("nombreDelRanking(%q) error: %v", corredor, err)
	}

	puntuaciones, err := historico.PuntuacionesEn(laNocturna, temporadaEnCurso)
	if err != nil {
		t.Fatalf("PuntuacionesEn(%q) error: %v", laNocturna, err)
	}

	i := slices.IndexFunc(puntuaciones, func(p Puntuacion) bool { return p.corredor == nombre })
	if i == -1 {
		t.Fatalf("%q no sale en las puntuaciones aunque corrió la carrera", corredor)
	}

	if got := puntuaciones[i].puntos; got != 0 {
		t.Errorf("puntos de %q = %d, want 0", corredor, got)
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

	if resultadosDistintos.Corredor != nombre || resultadosDistintos.Carrera.nombre != cidadeDeVigo || resultadosDistintos.Temporada != 2025 {
		t.Errorf("ResultadosDistintosError = %+v, want corredor %q, carrera %q y temporada 2025", resultadosDistintos, corredor, cidadeDeVigo)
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

	if got := puntuaciones[0].puntos; got != -5 {
		t.Errorf("puntos de %q = %d, want -5", corredor, got)
	}
}
