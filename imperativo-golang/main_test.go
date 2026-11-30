package main

import (
	"encoding/json"
	"log"
	"os"
	"reflect"
	"testing"
)

func slice_equal[T any](a, b []T) bool {
	if (len(a) == 0) && (len(b) == 0) {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if !reflect.DeepEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func bateria_testes(t *testing.T, historico Historico, matriz Matriz, ofertas Ofertas, saida_esperada Caso) {
	t.Run("Detectar ciclo", func(t *testing.T) {
		want := saida_esperada.Ciclo
		got := DetectarCiclo(matriz)

		if !slice_equal(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar matérias liberadas", func(t *testing.T) {
		want := saida_esperada.Liberadas
		got := ListarMatsLiberadas(historico, matriz, ofertas)

		if !slice_equal(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar matérias bloqueadas", func(t *testing.T) {
		want := saida_esperada.Bloqueadas
		got := ListarMatsBloqueadas(historico, matriz, ofertas)

		if !slice_equal(want, got) {
			t.Errorf("got %q want %q", got, want)
		}
	})

	t.Run("Listar grades mais perto do teto de CH", func(t *testing.T) {
		want := saida_esperada.Grades_maximas
		got := ListarGradesMaximas(historico, matriz, ofertas)

		if !slice_equal(want, got) {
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

	load_data("dados/historico.json", &historico_base)
	load_data("dados/matriz.json", &matriz_base)
	load_data("dados/oferta.json", &ofertas_base)

	var casos map[string]Caso
	dat_casos, _ := os.ReadFile("dados/saidas_esperadas.json")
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

		bateria_testes(t, h_teto, matriz_base, ofertas_base, casos["caso5"])
	})
}

func TestOrdenacaoEntradasDesordenadas(t *testing.T) {
	matriz := Matriz{
		Disciplinas: []Disciplina{
			{Codigo: "CC0115", Nome: "D15", Ch: 30, Prerequisitos: []string{}},
			{Codigo: "CC0106", Nome: "D06", Ch: 60, Prerequisitos: []string{"CC0104", "CC0102"}},
			{Codigo: "CC0110", Nome: "D10", Ch: 60, Prerequisitos: []string{}},
			{Codigo: "CC0104", Nome: "D04", Ch: 60, Prerequisitos: []string{"CC0103", "CC0101"}},
			{Codigo: "CC0102", Nome: "D02", Ch: 60, Prerequisitos: []string{}},
			{Codigo: "CC0101", Nome: "D01", Ch: 60, Prerequisitos: []string{}},
			{Codigo: "CC0103", Nome: "D03", Ch: 60, Prerequisitos: []string{}},
		},
	}
	historico := Historico{
		Aprovadas: []string{},
		Teto_ch:   90,
	}
	ofertas := Ofertas{
		Oferta: []OfertaDisc{
			{Codigo: "CC0115", Horarios: []Horario{{Dia: "SEG", Turno: "M"}}},
			{Codigo: "CC0110", Horarios: []Horario{{Dia: "TER", Turno: "M"}}},
			{Codigo: "CC0106", Horarios: []Horario{{Dia: "QUA", Turno: "M"}}},
			{Codigo: "CC0104", Horarios: []Horario{{Dia: "QUI", Turno: "M"}}},
			{Codigo: "CC0102", Horarios: []Horario{{Dia: "TER", Turno: "M"}}},
		},
	}

	gotLib := ListarMatsLiberadas(historico, matriz, ofertas)
	wantLib := []string{"CC0102", "CC0110", "CC0115"}
	if !slice_equal(wantLib, gotLib) {
		t.Errorf("liberadas: got %q want %q", gotLib, wantLib)
	}

	gotBloq := ListarMatsBloqueadas(historico, matriz, ofertas)
	wantBloq := []SaidaBloqueio{
		{Codigo: "CC0104", Faltam: []string{"CC0101", "CC0103"}},
		{Codigo: "CC0106", Faltam: []string{"CC0102", "CC0104"}},
	}
	if !slice_equal(wantBloq, gotBloq) {
		t.Errorf("bloqueadas: got %v want %v", gotBloq, wantBloq)
	}

	gotGrades := ListarGradesMaximas(historico, matriz, ofertas)
	wantGrades := [][]string{
		{"CC0102", "CC0115"},
		{"CC0110", "CC0115"},
	}
	if !slice_equal(wantGrades, gotGrades) {
		t.Errorf("grades_maximas: got %q want %q", gotGrades, wantGrades)
	}
}

func TestMaiorQuantidadeVenceMaiorCH(t *testing.T) {
	// Grupo A: 3 disciplinas de 30h = 90h (sem conflito entre si)
	// Grupo B: 2 disciplinas de 55h = 110h (qualquer combinação de 1 do grupo B + 2 do grupo A soma 115h > 110h)
	// Com teto 110h, o Grupo A (3 disciplinas, 90h) deve vencer o Grupo B (2 disciplinas, 110h).
	matriz := Matriz{
		Disciplinas: []Disciplina{
			{Codigo: "A1", Ch: 30, Prerequisitos: []string{}},
			{Codigo: "A2", Ch: 30, Prerequisitos: []string{}},
			{Codigo: "A3", Ch: 30, Prerequisitos: []string{}},
			{Codigo: "B1", Ch: 55, Prerequisitos: []string{}},
			{Codigo: "B2", Ch: 55, Prerequisitos: []string{}},
		},
	}
	historico := Historico{
		Aprovadas: []string{},
		Teto_ch:   110,
	}
	ofertas := Ofertas{
		Oferta: []OfertaDisc{
			{Codigo: "A1", Horarios: []Horario{{Dia: "SEG", Turno: "M"}}},
			{Codigo: "A2", Horarios: []Horario{{Dia: "TER", Turno: "M"}}},
			{Codigo: "A3", Horarios: []Horario{{Dia: "QUA", Turno: "M"}}},
			{Codigo: "B1", Horarios: []Horario{{Dia: "QUI", Turno: "M"}}},
			{Codigo: "B2", Horarios: []Horario{{Dia: "SEX", Turno: "M"}}},
		},
	}

	got := ListarGradesMaximas(historico, matriz, ofertas)
	want := [][]string{{"A1", "A2", "A3"}}
	if !slice_equal(want, got) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestTetoInsuficienteRetornaGradeVazia(t *testing.T) {
	matriz := Matriz{
		Disciplinas: []Disciplina{
			{Codigo: "CC0101", Ch: 60, Prerequisitos: []string{}},
			{Codigo: "CC0102", Ch: 60, Prerequisitos: []string{}},
		},
	}
	historico := Historico{
		Aprovadas: []string{},
		Teto_ch:   30,
	}
	ofertas := Ofertas{
		Oferta: []OfertaDisc{
			{Codigo: "CC0101", Horarios: []Horario{{Dia: "SEG", Turno: "M"}}},
			{Codigo: "CC0102", Horarios: []Horario{{Dia: "TER", Turno: "M"}}},
		},
	}

	got := ListarGradesMaximas(historico, matriz, ofertas)
	want := [][]string{{}}
	if !slice_equal(want, got) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSerializacaoJSONRegras(t *testing.T) {
	var historico_base Historico
	var matriz_base Matriz
	var ofertas_base Ofertas
	load_data("dados/historico.json", &historico_base)
	load_data("dados/matriz.json", &matriz_base)
	load_data("dados/oferta.json", &ofertas_base)

	var esperados map[string]json.RawMessage
	load_data("dados/saidas_esperadas.json", &esperados)

	compararJSON := func(t *testing.T, nome string, saida Caso, esperadoRaw json.RawMessage) {
		t.Helper()
		gotBytes, err := json.Marshal(saida)
		if err != nil {
			t.Fatalf("%s: erro ao serializar saída: %v", nome, err)
		}
		var gotObj any
		var wantObj any
		if err := json.Unmarshal(gotBytes, &gotObj); err != nil {
			t.Fatalf("%s: erro ao decodificar saída: %v", nome, err)
		}
		if err := json.Unmarshal(esperadoRaw, &wantObj); err != nil {
			t.Fatalf("%s: erro ao decodificar esperado: %v", nome, err)
		}
		if !reflect.DeepEqual(gotObj, wantObj) {
			t.Errorf("%s:\ngot:  %s\nwant: %s", nome, string(gotBytes), string(esperadoRaw))
		}
	}

	t.Run("JSON Caso 1", func(t *testing.T) {
		compararJSON(t, "caso1", MontarSaida(historico_base, matriz_base, ofertas_base), esperados["caso1"])
	})

	t.Run("JSON Caso 2 (ciclo -> demais chaves null)", func(t *testing.T) {
		var mat_invalida Matriz
		load_data("dados/caso2_ciclo.json", &mat_invalida)
		compararJSON(t, "caso2", MontarSaida(historico_base, mat_invalida, ofertas_base), esperados["caso2"])
	})

	t.Run("JSON Caso 3", func(t *testing.T) {
		var h_calouro Historico
		load_data("dados/caso3_historico_vazio.json", &h_calouro)
		compararJSON(t, "caso3", MontarSaida(h_calouro, matriz_base, ofertas_base), esperados["caso3"])
	})

	t.Run("JSON Caso 4 (conjuntos vazios [] e [[]])", func(t *testing.T) {
		var h_veterano Historico
		load_data("dados/caso4_historico_completo.json", &h_veterano)
		compararJSON(t, "caso4", MontarSaida(h_veterano, matriz_base, ofertas_base), esperados["caso4"])
	})

	t.Run("JSON Caso 5", func(t *testing.T) {
		var h_teto Historico
		load_data("dados/caso5_teto_reduzido.json", &h_teto)
		compararJSON(t, "caso5", MontarSaida(h_teto, matriz_base, ofertas_base), esperados["caso5"])
	})
}
