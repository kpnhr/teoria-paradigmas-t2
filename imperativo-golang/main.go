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

func ordenarStrings(lista []string) {
	for i := 1; i < len(lista); i++ {
		chave := lista[i]
		j := i - 1
		for j >= 0 && lista[j] > chave {
			lista[j+1] = lista[j]
			j--
		}
		lista[j+1] = chave
	}
}

func ordenarBloqueios(lista []SaidaBloqueio) {
	for i := 1; i < len(lista); i++ {
		chave := lista[i]
		j := i - 1
		for j >= 0 && lista[j].Codigo > chave.Codigo {
			lista[j+1] = lista[j]
			j--
		}
		lista[j+1] = chave
	}
}

func gradeMaior(a []string, b []string) bool {
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}
	for i := 0; i < minLen; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return len(a) > len(b)
}

func ordenarGrades(grades [][]string) {
	for i := 0; i < len(grades); i++ {
		ordenarStrings(grades[i])
	}
	for i := 1; i < len(grades); i++ {
		chave := grades[i]
		j := i - 1
		for j >= 0 && gradeMaior(grades[j], chave) {
			grades[j+1] = grades[j]
			j--
		}
		grades[j+1] = chave
	}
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
