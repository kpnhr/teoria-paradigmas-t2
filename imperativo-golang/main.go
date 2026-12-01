package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/urfave/cli/v3"
)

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
	for i := 0; i < len(matriz.Disciplinas); i++ {
		det := detect_ciclo(matriz.Disciplinas, matriz.Disciplinas[i], []string{matriz.Disciplinas[i].Codigo})
		if len(det) > 0 {
			return det
		}
	}
	return nil
}

func ListarMatsLiberadas(historico Historico, matriz Matriz, oferta Ofertas) []string {
	if len(DetectarCiclo(matriz)) > 0 {
		return nil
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
					break
				}
			}
		}

		// Se a quantidade de pré-requisitos concluídos for igual ao total de pré-requisitos,
		// significa que completamos todos eles.
		if pre_l == cursou {
			out = append(out, dx.Codigo)
		}
	}
	ordenarStrings(out)
	return out
}

func ListarMatsBloqueadas(historico Historico, matriz Matriz, ofertas Ofertas) []SaidaBloqueio {
	if len(DetectarCiclo(matriz)) > 0 {
		return nil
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
		faltam_mat := dedupe(exclude(dx.Prerequisitos, historico.Aprovadas...))
		ordenarStrings(faltam_mat)
		out = append(out, SaidaBloqueio{
			Codigo: dx.Codigo,
			Faltam: faltam_mat,
		})
	}
	ordenarBloqueios(out)
	return out
}

func temConflito(a Candidata, b Candidata) bool {
	for i := 0; i < len(a.Horarios); i++ {
		for j := 0; j < len(b.Horarios); j++ {
			if a.Horarios[i].Dia == b.Horarios[j].Dia && a.Horarios[i].Turno == b.Horarios[j].Turno {
				return true
			}
		}
	}
	return false
}

func conflitaComGrade(escolhidas []Candidata, c Candidata) bool {
	for i := 0; i < len(escolhidas); i++ {
		if temConflito(escolhidas[i], c) {
			return true
		}
	}
	return false
}

func montarCandidatas(liberadas []string, matriz Matriz, ofertas Ofertas) []Candidata {
	candidatas := []Candidata{}
	for i := 0; i < len(liberadas); i++ {
		cod := liberadas[i]
		ch := 0
		for j := 0; j < len(matriz.Disciplinas); j++ {
			if matriz.Disciplinas[j].Codigo == cod {
				ch = matriz.Disciplinas[j].Ch
				break
			}
		}
		var horarios []Horario
		for j := 0; j < len(ofertas.Oferta); j++ {
			if ofertas.Oferta[j].Codigo == cod {
				horarios = ofertas.Oferta[j].Horarios
				break
			}
		}
		candidatas = append(candidatas, Candidata{
			Codigo:   cod,
			Ch:       ch,
			Horarios: horarios,
		})
	}
	return candidatas
}

func buscarGradesMaximas(idx int, estado *EstadoBusca) {
	restantes := len(estado.Candidatas) - idx
	if len(estado.Escolhidas)+restantes < estado.MelhorTam {
		return
	}

	if idx == len(estado.Candidatas) {
		tam := len(estado.Escolhidas)
		if tam > estado.MelhorTam {
			estado.MelhorTam = tam
			grade := make([]string, tam)
			for i := 0; i < tam; i++ {
				grade[i] = estado.Escolhidas[i].Codigo
			}
			estado.Melhores = [][]string{grade}
		} else if tam == estado.MelhorTam {
			grade := make([]string, tam)
			for i := 0; i < tam; i++ {
				grade[i] = estado.Escolhidas[i].Codigo
			}
			estado.Melhores = append(estado.Melhores, grade)
		}
		return
	}

	c := estado.Candidatas[idx]
	if estado.ChAtual+c.Ch <= estado.TetoCh && !conflitaComGrade(estado.Escolhidas, c) {
		estado.Escolhidas = append(estado.Escolhidas, c)
		estado.ChAtual += c.Ch
		buscarGradesMaximas(idx+1, estado)
		estado.ChAtual -= c.Ch
		estado.Escolhidas = estado.Escolhidas[:len(estado.Escolhidas)-1]
	}

	buscarGradesMaximas(idx+1, estado)
}

func ListarGradesMaximas(historico Historico, matriz Matriz, ofertas Ofertas) [][]string {
	if len(DetectarCiclo(matriz)) > 0 {
		return nil
	}

	liberadas := ListarMatsLiberadas(historico, matriz, ofertas)
	candidatas := montarCandidatas(liberadas, matriz, ofertas)

	estado := EstadoBusca{
		Candidatas: candidatas,
		TetoCh:     historico.Teto_ch,
		Escolhidas: []Candidata{},
		ChAtual:    0,
		MelhorTam:  -1,
		Melhores:   [][]string{},
	}

	buscarGradesMaximas(0, &estado)
	ordenarGrades(estado.Melhores)
	return estado.Melhores
}

func MontarSaida(historico Historico, matriz Matriz, ofertas Ofertas) Caso {
	ciclo := DetectarCiclo(matriz)
	if len(ciclo) > 0 {
		return Caso{
			Ciclo:          ciclo,
			Liberadas:      nil,
			Bloqueadas:     nil,
			Grades_maximas: nil,
		}
	}
	return Caso{
		Ciclo:          nil,
		Liberadas:      ListarMatsLiberadas(historico, matriz, ofertas),
		Bloqueadas:     ListarMatsBloqueadas(historico, matriz, ofertas),
		Grades_maximas: ListarGradesMaximas(historico, matriz, ofertas),
	}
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

func sum(x []float64) float64 {
	o := 0.0
	for i := 0; i < len(x); i++ {
		o += x[i]
	}
	return o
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

			t2bench, t2empty := os.LookupEnv("T2_BENCH")
			if t2empty {
				runs_ciclo := []float64{}
				runs_liberadas := []float64{}
				runs_bloqueadas := []float64{}
				runs_grades_maximas := []float64{}

				t2runs, err := strconv.Atoi(t2bench)
				if err != nil {
					log.Fatalf("T2_BENCH precisa ser um número!")
				}

				// aquecer
				for i := 0; i < 100; i++ {
					DetectarCiclo(matriz)
					ListarMatsLiberadas(historico, matriz, ofertas)
					ListarMatsBloqueadas(historico, matriz, ofertas)
					ListarGradesMaximas(historico, matriz, ofertas)
				}
				for i := 0; i < t2runs; i++ {
					// Detecção de ciclo
					ciclo_i := time.Now()
					DetectarCiclo(matriz)
					ciclo_e := time.Now()
					runs_ciclo = append(runs_ciclo, ciclo_e.Sub(ciclo_i).Seconds())

					// Mats. liberadas
					lib_i := time.Now()
					ListarMatsLiberadas(historico, matriz, ofertas)
					lib_e := time.Now()
					runs_liberadas = append(runs_liberadas, lib_e.Sub(lib_i).Seconds())

					// Mats bloqueadas
					bloq_i := time.Now()
					ListarMatsBloqueadas(historico, matriz, ofertas)
					bloq_e := time.Now()
					runs_bloqueadas = append(runs_bloqueadas, bloq_e.Sub(bloq_i).Seconds())

					// Grades máximas
					max_i := time.Now()
					ListarGradesMaximas(historico, matriz, ofertas)
					max_e := time.Now()
					runs_grades_maximas = append(runs_grades_maximas, max_e.Sub(max_i).Seconds())
				}

				results := BenchResults{
					RunCount:           t2runs,
					MediaCiclo:         sum(runs_ciclo) / float64(t2runs),
					MediaLiberadas:     sum(runs_liberadas) / float64(t2runs),
					MediaBloqueadas:    sum(runs_bloqueadas) / float64(t2runs),
					MediaGradesMaximas: sum(runs_grades_maximas) / float64(t2runs),
					RunsCiclo:          runs_ciclo,
					RunsLiberadas:      runs_liberadas,
					RunsBloqueadas:     runs_bloqueadas,
					RunsGradesMaximas:  runs_grades_maximas,
				}
				out_j, _ := json.Marshal(results)
				fmt.Println(string(out_j))
				return nil
			}

			out := MontarSaida(historico, matriz, ofertas)
			out_j, _ := json.Marshal(out)
			fmt.Println(string(out_j))
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
