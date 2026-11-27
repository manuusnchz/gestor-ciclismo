package ranking

import "strings"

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

var sinTildes = strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U")

func NombreDelRanking(texto string) (Nombre, error) {
	sinParentesis, _, _ := strings.Cut(texto, "(")
	apellidos, nombre, _ := strings.Cut(sinParentesis, ",")

	return NuevoNombre(normalizar(nombre), normalizar(apellidos))
}

func normalizar(texto string) string {
	sinEspaciosRepetidos := strings.Join(strings.Fields(texto), " ")

	return sinTildes.Replace(strings.ToUpper(sinEspaciosRepetidos))
}
