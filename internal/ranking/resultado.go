package ranking

type Resultado struct {
	participo bool
	puntos    int
}

func ResultadoNoParticipo() Resultado {
	return Resultado{}
}
