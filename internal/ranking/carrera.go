package ranking

import "strings"

// Carrera es una carrera del ranking, identificada por su nombre exacto: es la misma carrera en distintas temporadas solo si se llama igual, y si cambia de nombre (edición, año, patrocinador) cuenta como otra carrera.
type Carrera struct {
	nombre string
}

// NewCarrera crea una carrera con el nombre tal como aparece en el ranking.
func NewCarrera(nombre string) (Carrera, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return Carrera{}, CarreraSinNombreError{}
	}

	return Carrera{nombre: nombre}, nil
}
