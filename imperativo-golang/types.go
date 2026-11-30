package main

// Disciplina e matriz de disciplinas
type Disciplina struct {
	Codigo        string   `json:"codigo"`
	Nome          string   `json:"nome"`
	Ch            int      `json:"ch"`
	Prerequisitos []string `json:"prerequisitos"`
}

type Matriz struct {
	Disciplinas []Disciplina `json:"disciplinas"`
}

// Horários e ofertas de horários
type Horario struct {
	Dia   string `json:"dia"`
	Turno string `json:"turno"`
}

type OfertaDisc struct {
	Codigo   string    `json:"codigo"`
	Horarios []Horario `json:"horarios"`
}

type Ofertas struct {
	Oferta []OfertaDisc `json:"oferta"`
}

// Histórico do aluno
type Historico struct {
	Aprovadas []string `json:"aprovadas"`
	Teto_ch   int      `json:"teto_ch"`
}

// Saídas esperadas
type SaidaBloqueio struct {
	Codigo string   `json:"codigo"`
	Faltam []string `json:"faltam"`
}

type Caso struct {
	Ciclo          []string        `json:"ciclo"`
	Liberadas      []string        `json:"liberadas"`
	Bloqueadas     []SaidaBloqueio `json:"bloqueadas"`
	Grades_maximas [][]string      `json:"grades_maximas"`
}
