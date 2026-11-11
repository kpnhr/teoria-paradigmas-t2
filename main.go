package main

func detect_ciclo(ds []Disciplina, d_atual Disciplina, ate_agora []string) []string {
	// Para cada disciplina nos pré-requisitos...
	for i := 0; i < len(d_atual.Prerequisitos); i++ {
		// Escanear a lista completa de disciplinas...
		for j := 0; j < len(ds); j++ {
			// Para cada disciplina procurada, verificar se ela é nosso pré-requisito.
			if ds[j].Codigo != d_atual.Prerequisitos[i] {
				continue
			}
			// Se ela for nosso pré-requisito, verifique se já vimos ela antes.
			for k := 0; k < len(ate_agora); k++ {
				if ds[j].Codigo == ate_agora[k] {
					// Retorne o caminho que tomamos até encontrar um requisito repitido
					return append(ate_agora, ds[j].Codigo)
				}
			}
			// Se não, continue, adicionando o pré-requisito à lista
			// Se a próxima etapa de recursão chegar em um pré-requisito que já vimos antes,
			// paramos aqui.
			detect_next := detect_ciclo(ds, ds[j], append(ate_agora, ds[j].Codigo))
			if len(detect_next) > 0 {
				return detect_next
			}
		}
	}
	// Eventualmente, chegaremos em uma disciplina sem pré-requisitos.
	// Como não tem nenhum caminho que leve a um ciclo infinito, retornamos
	// uma lista vazia
	return []string{}
}

func DetectarCiclo(matriz Matriz) []string {
	// fase 1: listar todas as dependências
	out := []string{}
	for i := 0; i < len(matriz.Disciplinas); i++ {
		det := detect_ciclo(matriz.Disciplinas, matriz.Disciplinas[i], []string{matriz.Disciplinas[i].Codigo})
		if len(det) > 0 {
			return det
		}
	}
	return out
}

func ListarMatsLiberadas(historico Historico, matriz Matriz) []string {
	if len(DetectarCiclo(matriz)) > 0 {
		return []string{}
	}

	out := []string{}
	// Para cada disciplina na matriz...
	for i := 0; i < len(matriz.Disciplinas); i++ {
		dx := matriz.Disciplinas[i]

		// Passe 1: evitar contagem de matérias já concluídas
		mat_cursada := false
		for k := 0; k < len(historico.Aprovadas); k++ {
			if historico.Aprovadas[k] == dx.Codigo {
				mat_cursada = true
				break
			}
		}
		if mat_cursada {
			continue
		}

		// Passe 2: contar de fato as matérias liberadas
		// Para cada disciplina nos pré-requisitos...
		pre_l := len(dx.Prerequisitos)
		cursou := 0
		for j := 0; j < pre_l; j++ {
			// Para cada disciplina que o aluno cursou...
			for k := 0; k < len(historico.Aprovadas); k++ {
				// Contar quantos pré-requisitos foram concluídos
				if historico.Aprovadas[k] == dx.Prerequisitos[j] {
					cursou++
				}
			}
		}

		// Se a quantidade de pré-requisitos concluídos for igual ao total de pré-requisitos,
		// significa que completamos todos eles.
		if pre_l == cursou {
			out = append(out, dx.Codigo)
		}
	}
	return out
}

func ListarMatsBloqueadas(historico Historico, matriz Matriz) []SaidaBloqueio {
	if len(DetectarCiclo(matriz)) > 0 {
		return []SaidaBloqueio{}
	}
	return []SaidaBloqueio{}
}

func ListarGradesMaximas(historico Historico, matriz Matriz, ofertas Ofertas) [][]string {
	if len(DetectarCiclo(matriz)) > 0 {
		return [][]string{}
	}
	return [][]string{}
}
