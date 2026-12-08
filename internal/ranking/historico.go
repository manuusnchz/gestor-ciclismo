package ranking

import (
	"cmp"
	"fmt"
	"slices"
)

type Historico struct {
	corredores map[Nombre]*Corredor
}

func NewHistorico(paginasPorTemporada map[int]string) (Historico, error) {
	historico := Historico{corredores: make(map[Nombre]*Corredor)}

	for temporada, pagina := range paginasPorTemporada {
		if err := historico.anotarPagina(temporada, pagina); err != nil {
			return Historico{}, err
		}
	}

	return historico, nil
}

func (h *Historico) anotarPagina(temporada int, pagina string) error {
	for _, fila := range filasDeLaPagina(pagina) {
		if err := h.anotarFila(temporada, fila); err != nil {
			return err
		}
	}

	return nil
}

func (h *Historico) anotarFila(temporada int, fila filaDeCorredor) error {
	nombre, err := nombreDelRanking(fila.corredor)
	if err != nil {
		return FilaDelRankingError{Temporada: temporada, Corredor: fila.corredor, Causa: err}
	}

	corredor := h.corredorLlamado(nombre)

	for _, celda := range fila.celdas {
		if err := anotarCelda(corredor, temporada, celda); err != nil {
			return FilaDelRankingError{Temporada: temporada, Corredor: fila.corredor, Carrera: celda.carrera, Causa: err}
		}
	}

	return nil
}

type FilaDelRankingError struct {
	Temporada int
	Corredor  string
	Carrera   string
	Causa     error
}

func (e FilaDelRankingError) Error() string {
	return fmt.Sprintf("temporada %d, corredor %q, carrera %q: %v", e.Temporada, e.Corredor, e.Carrera, e.Causa)
}

func (e FilaDelRankingError) Unwrap() error {
	return e.Causa
}

func (h *Historico) corredorLlamado(nombre Nombre) *Corredor {
	corredor, yaEstaba := h.corredores[nombre]
	if !yaEstaba {
		corredor = &Corredor{nombre: nombre, resultados: make(map[participacion]Resultado)}
		h.corredores[nombre] = corredor
	}

	return corredor
}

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

type Puntuacion struct {
	corredor Nombre
	puntos   int
}

func (h *Historico) PuntuacionesEn(nombreDeLaCarrera string, temporadaEnCurso int) ([]Puntuacion, error) {
	carrera, err := NewCarrera(nombreDeLaCarrera)
	if err != nil {
		return nil, err
	}

	var puntuaciones []Puntuacion

	for nombre, corredor := range h.corredores {
		puntos, laCorrio := corredor.puntosEn(carrera, temporadaEnCurso)
		if laCorrio {
			puntuaciones = append(puntuaciones, Puntuacion{corredor: nombre, puntos: puntos})
		}
	}

	slices.SortFunc(puntuaciones, deMasAMenosPuntos)

	return puntuaciones, nil
}

func deMasAMenosPuntos(a, b Puntuacion) int {
	return cmp.Or(
		cmp.Compare(b.puntos, a.puntos),
		cmp.Compare(a.corredor.apellidos, b.corredor.apellidos),
		cmp.Compare(a.corredor.nombre, b.corredor.nombre),
	)
}
