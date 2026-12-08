package ranking

import (
	"fmt"
	"strings"
)

type Nombre struct {
	nombre    string
	apellidos string
}

func nombreDelRanking(texto string) (Nombre, error) {
	sinParentesis, _, _ := strings.Cut(texto, "(")
	apellidos, nombre, _ := strings.Cut(sinParentesis, ",")
	nombre, apellidos = strings.TrimSpace(nombre), strings.TrimSpace(apellidos)

	if nombre == "" {
		return Nombre{}, NombreInvalidoError{Motivo: "falta el nombre"}
	}

	if apellidos == "" {
		return Nombre{}, NombreInvalidoError{Motivo: "faltan los apellidos"}
	}

	return Nombre{nombre: nombre, apellidos: apellidos}, nil
}

type NombreInvalidoError struct {
	Motivo string
}

func (e NombreInvalidoError) Error() string {
	return fmt.Sprintf("nombre inválido: %s", e.Motivo)
}
