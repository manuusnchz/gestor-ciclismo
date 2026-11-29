package ranking

import (
	"fmt"
	"maps"
	"os"
	"testing"
)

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

func paginasDelRanking(t *testing.T, temporadas ...int) map[int]string {
	t.Helper()

	paginasPorTemporada := make(map[int]string)
	for _, temporada := range temporadas {
		fichero := fmt.Sprintf("testdata/ranking-%d.html", temporada)

		contenido, err := os.ReadFile(fichero)
		if err != nil {
			t.Fatalf("os.ReadFile(%q) error: %v", fichero, err)
		}

		paginasPorTemporada[temporada] = string(contenido)
	}

	return paginasPorTemporada
}

func TestHistoricoDelRanking(t *testing.T) {
	paginasPorTemporada := paginasDelRanking(t, 2024, 2025, 2026)

	casos := []struct {
		caso     string
		prueba   string
		corredor string
		want     map[int]Resultado
	}{
		{
			caso:     "no la corre, puntúa y la corre sin puntuar, cambiando de comunidad",
			prueba:   "TROFEO GUERRITA -MEMORIAL JUAN ROMERO Y DIEGO SANCHEZ-",
			corredor: "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
			want: map[int]Resultado{
				2024: ResultadoNoParticipo(),
				2025: resultadoParticipo(t, 45),
				2026: resultadoParticipo(t, 0),
			},
		},
		{
			caso:     "temporada en la que no se corre la prueba",
			prueba:   "PISSEI - MEMORIAL PASCUAL MOMPARLER",
			corredor: "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
			want: map[int]Resultado{
				2024: ResultadoNoParticipo(),
				2025: resultadoParticipo(t, 0),
			},
		},
		{
			caso:     "corredor que no está en la tabla",
			prueba:   "TROFEO GUERRITA -MEMORIAL JUAN ROMERO Y DIEGO SANCHEZ-",
			corredor: "RUBIROLA VILA, MARC (SUB-23) (CAT)",
			want: map[int]Resultado{
				2024: ResultadoNoParticipo(),
				2025: ResultadoNoParticipo(),
				2026: ResultadoNoParticipo(),
			},
		},
	}

	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			carrera, err := NewCarrera(c.prueba, paginasPorTemporada)
			if err != nil {
				t.Fatalf("NewCarrera(%q) error: %v", c.prueba, err)
			}

			got := carrera.Historico(nombreDelRanking(t, c.corredor), temporadaEnCurso)
			if !maps.Equal(got, c.want) {
				t.Errorf("Historico(%q, %d) = %v, want %v", c.corredor, temporadaEnCurso, got, c.want)
			}
		})
	}
}
