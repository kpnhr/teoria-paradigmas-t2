package main

import (
	"encoding/json"
	"log"
	"os"
	"reflect"
	"testing"
)

func bateria_testes(t *testing.T, historico Historico, matriz Matriz, ofertas Ofertas, saida_esperada Caso) {
	t.Run("Detectar ciclo", func(t *testing.T) {
		want := saida_esperada.Ciclo
		got := DetectarCiclo(matriz)

		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar matérias liberadas", func(t *testing.T) {
		want := saida_esperada.Liberadas
		got := ListarMatsLiberadas(historico, matriz)

		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar matérias bloqueadas", func(t *testing.T) {
		want := saida_esperada.Bloqueadas
		got := ListarMatsBloqueadas(historico, matriz)

		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar grades mais perto do teto de CH", func(t *testing.T) {
		want := saida_esperada.Grades_maximas
		got := ListarGradesMaximas(historico, matriz, ofertas)

		if !reflect.DeepEqual(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})
}

func load_data[E any](fn string, val *E) {
	dat, read_err := os.ReadFile(fn)
	if read_err != nil {
		log.Fatal(read_err)
	}

	json_err := json.Unmarshal(dat, val)
	if json_err != nil {
		log.Fatal(json_err)
	}
}

func TestT2(t *testing.T) {
	// Carregando dados base
	var historico_base Historico
	var matriz_base Matriz
	var ofertas_base Ofertas

	/*
		dat1, de1 := os.ReadFile("dados/historico.json")
		json.Unmarshal(dat1, &historico_base)
		dat2, de2 := os.ReadFile("dados/matriz.json")
		json.Unmarshal(dat2, &matriz_base)
		dat3, de3 := os.ReadFile("dados/oferta.json")
		json.Unmarshal(dat3, &ofertas_base)
	*/
	load_data("dados/historico.json", &historico_base)
	load_data("dados/matriz.json", &matriz_base)
	load_data("dados/oferta.json", &ofertas_base)

	var casos map[string]Caso
	dat_casos, _ := os.ReadFile("saidas_esperadas.json")
	json.Unmarshal(dat_casos, &casos)

	t.Run("Caso 1: Entrada normal", func(t *testing.T) {
		bateria_testes(t, historico_base, matriz_base, ofertas_base, casos["caso1"])
	})

	t.Run("Caso 2: Matriz inválida", func(t *testing.T) {
		var mat_invalida Matriz
		load_data("dados/caso2_ciclo.json", &mat_invalida)
		//load_data("c2c_minimo.json", &mat_invalida)

		bateria_testes(t, historico_base, mat_invalida, ofertas_base, casos["caso2"])
	})

	t.Run("Caso 3: Aluno calouro", func(t *testing.T) {
		var h_calouro Historico
		load_data("dados/caso3_historico_vazio.json", &h_calouro)

		bateria_testes(t, h_calouro, matriz_base, ofertas_base, casos["caso3"])
	})

	t.Run("Caso 4: Aluno já cursou tudo", func(t *testing.T) {
		var h_veterano Historico
		load_data("dados/caso4_historico_completo.json", &h_veterano)

		bateria_testes(t, h_veterano, matriz_base, ofertas_base, casos["caso4"])
	})

	t.Run("Caso 5: Teto de 150h CH", func(t *testing.T) {
		var h_teto Historico
		load_data("dados/caso5_teto_reduzido.json", &h_teto)

		bateria_testes(t, h_teto, matriz_base, ofertas_base, casos["caso4"])
	})
}
