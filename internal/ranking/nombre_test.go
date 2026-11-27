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
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			mismoCorredor: true,
		},
		{
			caso:          "cambia la comunidad",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA LOPEZ, JUAN (SUB-23) (MUR)",
			mismoCorredor: true,
		},
		{
			caso:          "en una temporada no tiene comunidad",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA LOPEZ, JUAN (SUB-23)",
			mismoCorredor: true,
		},
		{
			caso:          "distintos apellidos",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA PEREZ, JUAN (SUB-23) (AND)",
			mismoCorredor: false,
		},
		{
			caso:          "distinto nombre",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA LOPEZ, PEDRO (SUB-23) (AND)",
			mismoCorredor: false,
		},
		{
			caso:          "con tildes",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCÍA LÓPEZ, JUAN (AND)",
			mismoCorredor: true,
		},
		{
			caso:          "en minúsculas",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "Garcia Lopez, Juan (AND)",
			mismoCorredor: true,
		},
		{
			caso:          "con espacios repetidos",
			texto:         "GARCIA LOPEZ, JUAN (SUB-23) (AND)",
			otroTexto:     "GARCIA  LOPEZ, JUAN (AND)",
			mismoCorredor: true,
		},
	}

	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			nombre, err := NombreDelRanking(c.texto)
			if err != nil {
				t.Fatalf("NombreDelRanking(%q) error: %v", c.texto, err)
			}

			otroNombre, err := NombreDelRanking(c.otroTexto)
			if err != nil {
				t.Fatalf("NombreDelRanking(%q) error: %v", c.otroTexto, err)
			}

			if got := nombre == otroNombre; got != c.mismoCorredor {
				t.Errorf("mismo corredor %q y %q = %v, want %v", c.texto, c.otroTexto, got, c.mismoCorredor)
			}
		})
	}
}

func TestNombreDelRankingSinApellidosONombreDaError(t *testing.T) {
	textos := []string{
		"GARCIA LOPEZ (SUB-23) (AND)",
		"GARCIA LOPEZ, (SUB-23) (AND)",
		", JUAN (SUB-23) (AND)",
		"(SUB-23) (AND)",
	}

	for _, texto := range textos {
		t.Run(texto, func(t *testing.T) {
			_, err := NombreDelRanking(texto)

			var nombreInvalido ErrorNombreInvalido
			if !errors.As(err, &nombreInvalido) {
				t.Errorf("NombreDelRanking(%q) error = %v, want ErrorNombreInvalido", texto, err)
			}
		})
	}
}
