package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// --- Estruturas de Entrada ---

type Disciplina struct {
	Codigo        string   `json:"codigo"`
	Nome          string   `json:"nome"`
	CH            int      `json:"ch"`
	Prerequisitos []string `json:"prerequisitos"`
}

type Matriz struct {
	Disciplinas []Disciplina `json:"disciplinas"`
}

type Historico struct {
	Aprovadas []string `json:"aprovadas"`
	TetoCH    int      `json:"teto_ch"`
}

type Horario struct {
	Dia   string `json:"dia"`
	Turno string `json:"turno"`
}

type OfertaItem struct {
	Codigo   string    `json:"codigo"`
	Horarios []Horario `json:"horarios"`
}

type Oferta struct {
	Itens []OfertaItem `json:"oferta"`
}

// --- Estruturas de Saída ---

type Bloqueada struct {
	Codigo string   `json:"codigo"`
	Faltam []string `json:"faltam"`
}

type Saida struct {
	Ciclo         []string    `json:"ciclo"`
	Liberadas     []string    `json:"liberadas"`
	Bloqueadas    []Bloqueada `json:"bloqueadas"`
	GradesMaximas [][]string  `json:"grades_maximas"`
}

// --- Funções Auxiliares Imperativas ---

func lerJSON(caminho string, destino any) error {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	return json.Unmarshal(dados, destino)
}

func contemString(lista []string, alvo string) bool {
	for i := 0; i < len(lista); i++ {
		if lista[i] == alvo {
			return true
		}
	}
	return false
}

func copiarStrings(origem []string) []string {
	copia := make([]string, len(origem))
	for i := 0; i < len(origem); i++ {
		copia[i] = origem[i]
	}
	return copia
}

// --- Algoritmos de Ordenação Manuais (Insertion Sort) ---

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

func ordenarDisciplinas(lista []Disciplina) {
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

func ordenarBloqueadas(lista []Bloqueada) {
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

func compararGrades(a, b []string) int {
	limite := len(a)
	if len(b) < limite {
		limite = len(b)
	}
	for i := 0; i < limite; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

func ordenarGrades(grades [][]string) {
	for i := 1; i < len(grades); i++ {
		chave := grades[i]
		j := i - 1
		for j >= 0 && compararGrades(grades[j], chave) > 0 {
			grades[j+1] = grades[j]
			j--
		}
		grades[j+1] = chave
	}
}

// --- 1. Detecção de Ciclo (DFS com 3 cores) ---

func buscarDisciplinaPorCodigo(disciplinas []Disciplina, codigo string) int {
	for i := 0; i < len(disciplinas); i++ {
		if disciplinas[i].Codigo == codigo {
			return i
		}
	}
	return -1
}

func detectarCiclo(disciplinas []Disciplina) []string {
	n := len(disciplinas)
	// Estados: 0 = não visitado, 1 = na pilha atual, 2 = finalizado
	estado := make([]int, n)
	pilha := make([]int, 0, n)
	var ciclo []string

	var dfs func(u int) bool
	dfs = func(u int) bool {
		estado[u] = 1
		pilha = append(pilha, u)

		prereqs := copiarStrings(disciplinas[u].Prerequisitos)
		ordenarStrings(prereqs)

		for i := 0; i < len(prereqs); i++ {
			v := buscarDisciplinaPorCodigo(disciplinas, prereqs[i])
			if v == -1 {
				continue
			}

			if estado[v] == 1 {
				// Ciclo encontrado: extrai o trecho da pilha a partir de v e fecha em v
				inicio := -1
				for k := 0; k < len(pilha); k++ {
					if pilha[k] == v {
						inicio = k
						break
					}
				}
				ciclo = make([]string, 0, len(pilha)-inicio+1)
				for k := inicio; k < len(pilha); k++ {
					ciclo = append(ciclo, disciplinas[pilha[k]].Codigo)
				}
				ciclo = append(ciclo, disciplinas[v].Codigo)
				return true
			}

			if estado[v] == 0 {
				if dfs(v) {
					return true
				}
			}
		}

		pilha = pilha[:len(pilha)-1]
		estado[u] = 2
		return false
	}

	for i := 0; i < n; i++ {
		if estado[i] == 0 {
			if dfs(i) {
				return ciclo
			}
		}
	}

	return nil
}

// --- 2 e 3. Classificação de Liberadas e Bloqueadas ---

func classificarOferta(matriz Matriz, historico Historico, oferta Oferta) ([]string, []Bloqueada) {
	liberadas := make([]string, 0)
	bloqueadas := make([]Bloqueada, 0)

	for i := 0; i < len(oferta.Itens); i++ {
		cod := oferta.Itens[i].Codigo

		// Ignora disciplinas já cursadas/aprovadas
		if contemString(historico.Aprovadas, cod) {
			continue
		}

		idx := buscarDisciplinaPorCodigo(matriz.Disciplinas, cod)
		if idx == -1 {
			continue
		}

		prereqs := matriz.Disciplinas[idx].Prerequisitos
		faltam := make([]string, 0)

		for j := 0; j < len(prereqs); j++ {
			if !contemString(historico.Aprovadas, prereqs[j]) {
				faltam = append(faltam, prereqs[j])
			}
		}

		if len(faltam) == 0 {
			liberadas = append(liberadas, cod)
		} else {
			ordenarStrings(faltam)
			bloqueadas = append(bloqueadas, Bloqueada{
				Codigo: cod,
				Faltam: faltam,
			})
		}
	}

	ordenarStrings(liberadas)
	ordenarBloqueadas(bloqueadas)

	return liberadas, bloqueadas
}

// --- 4. Cálculo das Grades Máximas (Backtracking com Poda) ---

func buscarOfertaPorCodigo(itens []OfertaItem, codigo string) int {
	for i := 0; i < len(itens); i++ {
		if itens[i].Codigo == codigo {
			return i
		}
	}
	return -1
}

func temConflitoHorario(a, b []Horario) bool {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i].Dia == b[j].Dia && a[i].Turno == b[j].Turno {
				return true
			}
		}
	}
	return false
}

func calcularGradesMaximas(matriz Matriz, historico Historico, oferta Oferta, liberadas []string) [][]string {
	n := len(liberadas)

	// Pré-computa carga horária e matriz de conflitos para as disciplinas liberadas
	chs := make([]int, n)
	horarios := make([][]Horario, n)
	for i := 0; i < n; i++ {
		idxM := buscarDisciplinaPorCodigo(matriz.Disciplinas, liberadas[i])
		if idxM != -1 {
			chs[i] = matriz.Disciplinas[idxM].CH
		}
		idxO := buscarOfertaPorCodigo(oferta.Itens, liberadas[i])
		if idxO != -1 {
			horarios[i] = oferta.Itens[idxO].Horarios
		}
	}

	conflito := make([][]bool, n)
	for i := 0; i < n; i++ {
		conflito[i] = make([]bool, n)
		for j := 0; j < n; j++ {
			if i != j {
				conflito[i][j] = temConflitoHorario(horarios[i], horarios[j])
			}
		}
	}

	// Estado mutável da busca: a grade vazia é sempre uma solução válida inicial de tamanho 0
	melhorTamanho := 0
	melhores := [][]string{make([]string, 0)}
	atual := make([]int, 0, n)

	var backtrack func(idx int, chAtual int)
	backtrack = func(idx int, chAtual int) {
		// Poda: mesmo pegando todas as restantes, não alcança o melhor tamanho já encontrado
		if len(atual)+(n-idx) < melhorTamanho {
			return
		}

		if idx == n {
			if len(atual) > melhorTamanho {
				melhorTamanho = len(atual)
				melhores = make([][]string, 0)
			}
			if len(atual) == melhorTamanho {
				grade := make([]string, len(atual))
				for k := 0; k < len(atual); k++ {
					grade[k] = liberadas[atual[k]]
				}
				melhores = append(melhores, grade)
			}
			return
		}

		// Ramo 1: tenta incluir liberadas[idx]
		if chAtual+chs[idx] <= historico.TetoCH {
			podeIncluir := true
			for k := 0; k < len(atual); k++ {
				if conflito[idx][atual[k]] {
					podeIncluir = false
					break
				}
			}
			if podeIncluir {
				atual = append(atual, idx)
				backtrack(idx+1, chAtual+chs[idx])
				atual = atual[:len(atual)-1]
			}
		}

		// Ramo 2: não inclui liberadas[idx]
		backtrack(idx+1, chAtual)
	}

	backtrack(0, 0)
	ordenarGrades(melhores)

	return melhores
}

// --- Ponto de Entrada ---

func main() {
	caminhoMatriz := flag.String("matriz", "dados/matriz.json", "Caminho para o arquivo matriz.json")
	caminhoHistorico := flag.String("historico", "dados/historico.json", "Caminho para o arquivo historico.json")
	caminhoOferta := flag.String("oferta", "dados/oferta.json", "Caminho para o arquivo oferta.json")
	flag.Parse()

	var matriz Matriz
	if err := lerJSON(*caminhoMatriz, &matriz); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler matriz: %v\n", err)
		os.Exit(1)
	}

	var historico Historico
	if err := lerJSON(*caminhoHistorico, &historico); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler historico: %v\n", err)
		os.Exit(1)
	}

	var oferta Oferta
	if err := lerJSON(*caminhoOferta, &oferta); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler oferta: %v\n", err)
		os.Exit(1)
	}

	// Ordena disciplinas da matriz para garantir determinismo na busca de ciclos
	ordenarDisciplinas(matriz.Disciplinas)

	var saida Saida

	// 1. Validação de ciclo roda sempre primeiro
	ciclo := detectarCiclo(matriz.Disciplinas)
	if ciclo != nil {
		saida.Ciclo = ciclo
		// As demais chaves permanecem nil -> serializadas como null
	} else {
		liberadas, bloqueadas := classificarOferta(matriz, historico, oferta)
		gradesMaximas := calcularGradesMaximas(matriz, historico, oferta, liberadas)

		saida.Ciclo = nil
		saida.Liberadas = liberadas
		saida.Bloqueadas = bloqueadas
		saida.GradesMaximas = gradesMaximas
	}

	jsonSaida, err := json.MarshalIndent(saida, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao gerar JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(jsonSaida))
}
