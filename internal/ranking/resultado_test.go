package ranking

import (
	"errors"
	"testing"
)

func TestResultadoParticipoRechazaPuntosNegativos(t *testing.T) {
	_, err := ResultadoParticipo(-1)

	var puntosNegativos ErrorPuntosNegativos
	if !errors.As(err, &puntosNegativos) {
		t.Errorf("ResultadoParticipo(-1) error = %v, want ErrorPuntosNegativos", err)
	}
}
