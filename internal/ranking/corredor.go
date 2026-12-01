package ranking

// Corredor es un corredor del ranking con los resultados que ha sacado en cada carrera y temporada que ha corrido.
type Corredor struct {
	nombre     Nombre
	resultados map[participacion]Resultado
}

type participacion struct {
	carrera   Carrera
	temporada int
}
