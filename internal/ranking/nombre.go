package ranking

import (
	"fmt"
	"strings"
)

func nombreDelRanking(texto string) (string, error) {
	sinParentesis, _, _ := strings.Cut(texto, "(")
	apellidos, nombre, _ := strings.Cut(sinParentesis, ",")
	nombre, apellidos = strings.TrimSpace(nombre), strings.TrimSpace(apellidos)

	if nombre == "" {
		return "", NombreInvalidoError{Motivo: "falta el nombre"}
	}

	if apellidos == "" {
		return "", NombreInvalidoError{Motivo: "faltan los apellidos"}
	}

	return apellidos + ", " + nombre, nil
}

type NombreInvalidoError struct {
	Motivo string
}

func (e NombreInvalidoError) Error() string {
	return fmt.Sprintf("nombre inválido: %s", e.Motivo)
}
