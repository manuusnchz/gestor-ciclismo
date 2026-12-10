package ranking

import "fmt"

type Nombre struct {
	nombre    string
	apellidos string
}

func NuevoNombre(nombre string, apellidos string) (Nombre, error) {
	if nombre == "" {
		return Nombre{}, ErrorNombreInvalido{Motivo: "falta el nombre"}
	}

	if apellidos == "" {
		return Nombre{}, ErrorNombreInvalido{Motivo: "faltan los apellidos"}
	}

	return Nombre{
		nombre:    nombre,
		apellidos: apellidos,
	}, nil
}

type ErrorNombreInvalido struct {
	Motivo string
}

func (e ErrorNombreInvalido) Error() string {
	return fmt.Sprintf("nombre inválido: %s", e.Motivo)
}
