package ranking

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
