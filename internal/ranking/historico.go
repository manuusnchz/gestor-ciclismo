package ranking

import (
	"cmp"
	"slices"
)

// Historico reúne a todos los corredores del ranking con sus resultados en todas las temporadas; es la única fuente de verdad de HU001.
type Historico struct {
	corredores map[Nombre]*Corredor
}

// NewHistorico construye el histórico con la página del ranking de cada temporada.
func NewHistorico(paginasPorTemporada map[int]string) (Historico, error) {
	historico := Historico{corredores: make(map[Nombre]*Corredor)}

	for temporada, pagina := range paginasPorTemporada {
		if err := historico.anotarPagina(temporada, pagina); err != nil {
			return Historico{}, err
		}
	}

	return historico, nil
}

// anotarPagina anota los resultados de todos los corredores que aparecen en la página de una temporada.
func (h *Historico) anotarPagina(temporada int, pagina string) error {
	for _, fila := range filasDeLaPagina(pagina) {
		if err := h.anotarFila(temporada, fila); err != nil {
			return err
		}
	}

	return nil
}

// anotarFila anota al corredor de una fila del ranking sus resultados en las carreras de esa temporada.
func (h *Historico) anotarFila(temporada int, fila filaDeCorredor) error {
	nombre, err := nombreDelRanking(fila.corredor)
	if err != nil {
		return err
	}

	corredor := h.corredorLlamado(nombre)

	for _, celda := range fila.celdas {
		if err := anotarCelda(corredor, temporada, celda); err != nil {
			return err
		}
	}

	return nil
}

// corredorLlamado devuelve el corredor del histórico con ese nombre y, si todavía no estaba, lo añade.
func (h *Historico) corredorLlamado(nombre Nombre) *Corredor {
	corredor, yaEstaba := h.corredores[nombre]
	if !yaEstaba {
		corredor = &Corredor{nombre: nombre, resultados: make(map[participacion]Resultado)}
		h.corredores[nombre] = corredor
	}

	return corredor
}

// anotarCelda anota al corredor el resultado de una carrera del ranking, si la corrió.
func anotarCelda(corredor *Corredor, temporada int, celda celdaDeCarrera) error {
	if celda.estaVacia() {
		return nil
	}

	carrera, err := NewCarrera(celda.carrera)
	if err != nil {
		return err
	}

	resultado, err := resultadoDeLaCelda(celda.contenido)
	if err != nil {
		return err
	}

	return corredor.anotar(carrera, temporada, resultado)
}

// Puntuacion es lo que ha sumado un corredor en una carrera entre la temporada en curso y las dos anteriores.
type Puntuacion struct { // sin campos públicos ni métodos hasta que algún issue necesite leerla desde fuera del paquete
	corredor Nombre
	puntos   int
}

// PuntuacionesEn devuelve los corredores que han corrido la carrera en la temporada en curso o en las dos anteriores, de más a menos puntos y, si empatan, por orden alfabético. Solo cuenta las ediciones con el mismo nombre: si la carrera ha cambiado de nombre, salen solo los que han corrido las ediciones con el nombre que se consulta.
func (h *Historico) PuntuacionesEn(carrera Carrera, temporadaEnCurso int) []Puntuacion {
	var puntuaciones []Puntuacion

	for nombre, corredor := range h.corredores {
		puntos, laCorrio := corredor.puntosEn(carrera, temporadaEnCurso)
		if laCorrio {
			puntuaciones = append(puntuaciones, Puntuacion{corredor: nombre, puntos: puntos})
		}
	}

	slices.SortFunc(puntuaciones, deMasAMenosPuntos)

	return puntuaciones
}

// deMasAMenosPuntos ordena dos puntuaciones de más a menos puntos y, si empatan, por apellidos y nombre.
func deMasAMenosPuntos(a, b Puntuacion) int {
	return cmp.Or(
		cmp.Compare(b.puntos, a.puntos),
		cmp.Compare(a.corredor.apellidos, b.corredor.apellidos),
		cmp.Compare(a.corredor.nombre, b.corredor.nombre),
	)
}
