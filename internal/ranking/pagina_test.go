package ranking

import (
	"errors"
	"testing"
)

func TestNombreDelRankingReconoceAlMismoCorredor(t *testing.T) {
	casos := []struct {
		caso          string
		texto         string
		otroTexto     string
		mismoCorredor bool
	}{
		{
			caso:          "mismo texto en dos temporadas",
			texto:         "GARCIA TOMAS, PEDRO (SUB-23) (MUR)",
			otroTexto:     "GARCIA TOMAS, PEDRO (SUB-23) (MUR)",
			mismoCorredor: true,
		},
		{
			caso:          "cambia la comunidad",
			texto:         "GONZALEZ ANTIVAR, JUAN JERONIMO (SUB-23) (CYL)",
			otroTexto:     "GONZALEZ ANTIVAR, JUAN JERONIMO (SUB-23) (GAL)",
			mismoCorredor: true,
		},
		{
			caso:          "en una temporada no tiene comunidad",
			texto:         "FUENTES CAPORALI, ENZO (SUB-23) (CAT)",
			otroTexto:     "FUENTES CAPORALI, ENZO (SUB-23)",
			mismoCorredor: true,
		},
		{
			caso:          "distintos apellidos",
			texto:         "GARCIA TOMAS, PEDRO (SUB-23) (MUR)",
			otroTexto:     "GARCIA MARCO, PEDRO (SUB-23) (MAD)",
			mismoCorredor: false,
		},
		{
			caso:          "distinto nombre",
			texto:         "LOZANO NAVARRO, ADRIAN (SUB-23) (MUR)",
			otroTexto:     "LOZANO NAVARRO, JUAN PEDRO (SUB-23) (MUR)",
			mismoCorredor: false,
		},
		{
			caso:          "con tildes",
			texto:         "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
			otroTexto:     "CAMBARERI, BERNARDO GASTÓN (SUB-23) (EUS)",
			mismoCorredor: true,
		},
		{
			caso:          "en minúsculas",
			texto:         "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
			otroTexto:     "Cambareri, Bernardo Gaston (SUB-23) (EUS)",
			mismoCorredor: true,
		},
		{
			caso:          "con espacios repetidos",
			texto:         "CAMBARERI, BERNARDO GASTON (SUB-23) (EUS)",
			otroTexto:     "CAMBARERI, BERNARDO GASTON  (SUB-23) (GAL)",
			mismoCorredor: true,
		},
	}

	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			nombre, err := nombreDelRanking(c.texto)
			if err != nil {
				t.Fatalf("nombreDelRanking(%q) error: %v", c.texto, err)
			}

			otroNombre, err := nombreDelRanking(c.otroTexto)
			if err != nil {
				t.Fatalf("nombreDelRanking(%q) error: %v", c.otroTexto, err)
			}

			if got := nombre == otroNombre; got != c.mismoCorredor {
				t.Errorf("mismo corredor %q y %q = %v, want %v", c.texto, c.otroTexto, got, c.mismoCorredor)
			}
		})
	}
}

func TestNombreDelRankingSinApellidosONombreDaError(t *testing.T) {
	textos := []string{
		"ALMADA (SUB-23)",
		"ALMADA, (SUB-23)",
		", JONATHAN (SUB-23)",
		"(SUB-23)",
	}

	for _, texto := range textos {
		t.Run(texto, func(t *testing.T) {
			_, err := nombreDelRanking(texto)

			var nombreInvalido ErrorNombreInvalido
			if !errors.As(err, &nombreInvalido) {
				t.Errorf("nombreDelRanking(%q) error = %v, want ErrorNombreInvalido", texto, err)
			}
		})
	}
}

func TestResultadoDeLaCeldaRechazaPuntosNegativos(t *testing.T) {
	_, err := resultadoDeLaCelda("-1")

	var puntosNegativos ErrorPuntosNegativos
	if !errors.As(err, &puntosNegativos) {
		t.Errorf("resultadoDeLaCelda(%q) error = %v, want ErrorPuntosNegativos", "-1", err)
	}
}
