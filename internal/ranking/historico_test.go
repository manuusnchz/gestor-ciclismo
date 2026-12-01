package ranking

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	temporadaEnCurso = 2026
	trofeoGuerrita   = "TROFEO GUERRITA -MEMORIAL JUAN ROMERO Y DIEGO SANCHEZ-"
)

// paginaDelRanking lee de testdata el recorte de una página del ranking.
func paginaDelRanking(t *testing.T, fichero string) string {
	t.Helper()

	ruta := filepath.Join("testdata", fichero)

	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error: %v", ruta, err)
	}

	return string(contenido)
}

// puntuacionesDelTrofeoGuerrita construye el histórico con los recortes de las tres temporadas y consulta el Trofeo Guerrita.
func puntuacionesDelTrofeoGuerrita(t *testing.T) []Puntuacion {
	t.Helper()

	historico, err := NewHistorico(map[int]string{
		2024: paginaDelRanking(t, "ranking-2024.html"),
		2025: paginaDelRanking(t, "ranking-2025.html"),
		2026: paginaDelRanking(t, "ranking-2026.html"),
	})
	if err != nil {
		t.Fatalf("NewHistorico() error: %v", err)
	}

	carrera, err := NewCarrera(trofeoGuerrita)
	if err != nil {
		t.Fatalf("NewCarrera(%q) error: %v", trofeoGuerrita, err)
	}

	return historico.PuntuacionesEn(carrera, temporadaEnCurso)
}

func TestPuntuacionesEnOrdenaDeMasAMenosPuntosYLosEmpatesPorOrdenAlfabetico(t *testing.T) {
	puntuaciones := puntuacionesDelTrofeoGuerrita(t)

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
