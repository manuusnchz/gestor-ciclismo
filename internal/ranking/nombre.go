package ranking

import "strings"

func nombreDelRanking(texto string) string {
	sinParentesis, _, _ := strings.Cut(texto, "(")
	apellidos, nombre, _ := strings.Cut(sinParentesis, ",")

	return strings.TrimSpace(apellidos) + ", " + strings.TrimSpace(nombre)
}
