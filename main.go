package main

type value_disc struct {
	nome          string
	ch            int
	prerequisitos []string
}

type CicloError struct {
	Cadeia []string
}

func build_matriz_map(matriz Matriz) (out map[string]value_disc) {
	for i := 0; i < len(matriz.Disciplinas); i++ {
		disc := matriz.Disciplinas[i]
		out[disc.Codigo] = value_disc{
			nome:          disc.Nome,
			ch:            disc.Ch,
			prerequisitos: disc.Prerequisitos,
		}
	}
	return
}

func di_to_vd(disc Disciplina) value_disc {
	return value_disc{
		nome:          disc.Nome,
		ch:            disc.Ch,
		prerequisitos: disc.Prerequisitos,
	}
}

func chain_append[T any](a []T, b []T) []T {
	var out []T = a
	for i := 0; i < len(b); i++ {
		out = append(out, b[i])
	}
	return out
}

/*
	func walk_dependencies(mmap map[string]value_disc, current value_disc) (out []string) {
		for i := 0; i < len(current.prerequisitos); i++ {
			out = chain_append(out, walk_dependencies(mmap, mmap[current.prerequisitos[i]]))
		}
		return
	}
*/
/*
func rec_dependencies(d []Disciplina, dx Disciplina, carry []string) ([]string, error) {
	out := carry
	for i := 0; i < len(dx.Prerequisitos); i++ {
		for j := 0; j < len(d); j++ {
			if d[j].Codigo == dx.Prerequisitos[i] {
				// Encontramos a disciplina que está na lista de pré-requisitos da disciplina atual
				for k := 0; k < len(carry); k++ {
					if carry[k] == d[j].Codigo {
						// A disciplina que encontramos já está na lista de pré-requisitos!
						return carry, errors.New("Ciclo infinito encontrado!")
					}
				}

				recurse_out, recurse_err := rec_dependencies(d, d[j], out)
				if recurse_err != nil {
					return recurse_out, recurse_err
				}
				out = chain_append(out, recurse_out)
			}
		}
	}
	return out, nil
}
*/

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
		/*
			rec_out, rec_err := rec_dependencies(matriz.Disciplinas, matriz.Disciplinas[i], []string{matriz.Disciplinas[i].Codigo})
			if rec_err != nil {
				return rec_out
			}
		*/
		det := detect_ciclo(matriz.Disciplinas, matriz.Disciplinas[i], []string{matriz.Disciplinas[i].Codigo})
		if len(det) > 0 {
			return det
		}
	}
	return out
}

func ListarMatsLiberadas(historico Historico, matriz Matriz) []string {
	return []string{}
}

func ListarMatsBloqueadas(historico Historico, matriz Matriz) []SaidaBloqueio {
	return []SaidaBloqueio{}
}

func ListarGradesMaximas(historico Historico, matriz Matriz, ofertas Ofertas) [][]string {
	return [][]string{}
}
