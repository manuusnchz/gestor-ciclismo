package ranking

import "fmt"

// NombreInvalidoError indica que el nombre de un corredor del ranking no tiene nombre o apellidos.
type NombreInvalidoError struct {
	Motivo string
}

func (e NombreInvalidoError) Error() string {
	return fmt.Sprintf("nombre inválido: %s", e.Motivo)
}

// PuntosNoNumericosError indica que una celda del ranking tiene algo que no es un número.
type PuntosNoNumericosError struct {
	Texto string
}

func (e PuntosNoNumericosError) Error() string {
	return fmt.Sprintf("los puntos no son un número: %q", e.Texto)
}

// CarreraSinNombreError indica que una carrera del ranking no tiene nombre.
type CarreraSinNombreError struct{}

func (e CarreraSinNombreError) Error() string {
	return "la carrera no tiene nombre"
}
