package main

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
