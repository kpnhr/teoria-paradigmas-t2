package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func is_in[T comparable](a []T, b T) bool {
	for i := 0; i < len(a); i++ {
		if a[i] == b {
			return true
		}
	}
	return false
}

func dedupe[T comparable](a []T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if !is_in(out, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}

func filter[T comparable](a []T, b ...T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if is_in(b, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}

func exclude[T comparable](a []T, b ...T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if !is_in(b, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}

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

func walk_deps(ds []Disciplina, d_atual Disciplina, ate_agora []string) []string {
	// Versão modificada de detect_ciclo que assume que não há ciclo.
	// Para cada disciplina nos pré-requisitos...
	out := ate_agora
	for i := 0; i < len(d_atual.Prerequisitos); i++ {
		// Escanear a lista completa de disciplinas...
		for j := 0; j < len(ds); j++ {
			// Para cada disciplina procurada, verificar se ela é nosso pré-requisito.
			if ds[j].Codigo != d_atual.Prerequisitos[i] {
				continue
			}
			// Se ela for nosso pré-requisito, rodar walk_deps nela
			out = append(out, walk_deps(ds, ds[j], append(out, ds[j].Codigo))...)
		}
	}
	return out
}

func is_ofertado(d string, o Ofertas) bool {
	for i := 0; i < len(o.Oferta); i++ {
		if d == o.Oferta[i].Codigo {
			return true
		}
	}
	return false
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

func ListarMatsLiberadas(historico Historico, matriz Matriz, oferta Ofertas) []string {
	if len(DetectarCiclo(matriz)) > 0 {
		return []string{}
	}

	out := []string{}
	// Para cada disciplina na matriz...
	for i := 0; i < len(matriz.Disciplinas); i++ {
		dx := matriz.Disciplinas[i]
		// Ignorar matérias não ofertadas
		if !is_ofertado(dx.Codigo, oferta) {
			continue
		}

		// Passe 1: evitar contagem de matérias já concluídas ou que não estão ofertadas
		if is_in(historico.Aprovadas, dx.Codigo) {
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

func ListarMatsBloqueadas(historico Historico, matriz Matriz, ofertas Ofertas) []SaidaBloqueio {
	if len(DetectarCiclo(matriz)) > 0 {
		return []SaidaBloqueio{}
	}
	mats_lib := ListarMatsLiberadas(historico, matriz, ofertas)
	blacklist := dedupe(append(mats_lib, historico.Aprovadas...))

	out := []SaidaBloqueio{}
	// Para cada disciplina na matriz...
	for i := 0; i < len(matriz.Disciplinas); i++ {
		dx := matriz.Disciplinas[i]
		// Ignorar matérias não ofertadas
		if !is_ofertado(dx.Codigo, ofertas) {
			continue
		}

		// Ignorar aprovadas e liberadas
		if is_in(blacklist, dx.Codigo) {
			continue
		}

		// Filtrar pré-requisitos, ignorando as que já cursamos
		faltam_mat := exclude(dx.Prerequisitos, historico.Aprovadas...)
		out = append(out, SaidaBloqueio{
			Codigo: dx.Codigo,
			Faltam: dedupe(faltam_mat),
		})
	}
	return out
}

func ListarGradesMaximas(historico Historico, matriz Matriz, ofertas Ofertas) [][]string {
	if len(DetectarCiclo(matriz)) > 0 {
		return [][]string{}
	}
	return [][]string{}
}

func load_json[E any](fn string, val *E) {
	dat, read_err := os.ReadFile(fn)
	if read_err != nil {
		log.Fatal(read_err)
	}

	json_err := json.Unmarshal(dat, val)
	if json_err != nil {
		log.Fatal(json_err)
	}
}

func main() {
	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "historico",
				Value: "dados/historico.json",
				Usage: "JSON contendo o histórico do aluno",
			},
			&cli.StringFlag{
				Name:  "matriz",
				Value: "dados/matriz.json",
				Usage: "JSON contendo a matriz do curso",
			},
			&cli.StringFlag{
				Name:  "ofertas",
				Value: "dados/oferta.json",
				Usage: "JSON contendo as matérias atualmente ofertadas",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			var historico Historico
			var matriz Matriz
			var ofertas Ofertas

			load_json(cmd.String("historico"), &historico)
			load_json(cmd.String("matriz"), &matriz)
			load_json(cmd.String("ofertas"), &ofertas)
			out := Caso{
				Ciclo:          DetectarCiclo(matriz),
				Liberadas:      ListarMatsLiberadas(historico, matriz, ofertas),
				Bloqueadas:     ListarMatsBloqueadas(historico, matriz, ofertas),
				Grades_maximas: ListarGradesMaximas(historico, matriz, ofertas),
			}
			out_j, _ := json.Marshal(out)
			fmt.Println(string(out_j))
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
