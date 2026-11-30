# Gerado por IA - Go
Rode com `go run main.go`. Opções: 
```
-historico string
        Caminho para o arquivo historico.json (default "dados/historico.json")
  -matriz string
        Caminho para o arquivo matriz.json (default "dados/matriz.json")
  -oferta string
        Caminho para o arquivo oferta.json (default "dados/oferta.json")
```

Modelo usado: Google Gemini 4 Neon Médio, modo Chat (via gemini.google.com)
# Prompt
```
Crie um programa CLI em Golang que, dada a matriz curricular de um curso, o histórico de um aluno e a oferta de disciplinas do próximo semestre, imprime um JSON com exatamente as seguintes chaves:
\```
{
  "ciclo":          null  ou  ["CC0106", "CC0109", "CC0106"],
  "liberadas":      ["CC0104", "CC0110", ...],
  "bloqueadas":     [ {"codigo": "CC0106", "faltam": ["CC0104"]}, ... ],
  "grades_maximas": [ ["CC0104","CC0112","CC0114","CC0115"], ... ]
}
\```

Cada chave corresponde a quatro perguntas que o programa deve responder:
- **A matriz curricular é válida?** Uma matriz com ciclo de pré-requisitos — A exige B, que exige A — é erro de cadastro. Antes de usar a matriz curricular, verifique se existem ciclos. Chave: `ciclo`
- **Quais disciplinas o aluno está liberado a cursar?** As que estão na oferta, que ele ainda não cursou, e cujos pré-requisitos **diretos** ele já cumpriu. Chave: `liberadas`
- **Quais estão bloqueadas, e por quê?** Para cada disciplina da oferta que ele não pode cursar, listar todos os pré-requisitos diretos não cumpridos, em ordem crescente de código. Não basta dizer "bloqueada", e não basta citar um quando faltam dois. Chave: `bloqueadas`
- **Qual é a maior grade possível?** O conjunto de disciplinas liberadas com o maior número de disciplinas que não tenha nenhum conflito de horário e cuja soma de carga horária caiba no teto. Se houver empate no número de disciplinas, liste todas as soluções empatadas. Chave: `grades_maximas`

Regras de saída:
- **A validação de ciclo deve sempre rodar primeiro.** Se houver ciclo, a chave "ciclo" deverá conter o caminho que o gerou e todas as outras chaves deverão ser null.
- **Toda lista é ordenada.** Códigos em ordem crescente dentro de cada lista; "bloqueadas" ordenada por codigo; "grades_maximas" em ordem lexicográfica entre as grades.
- **Conjunto vazio é lista vazia**, não null e não ausência da chave. Quando não há nenhuma grade possível, "grades_maximas" é `[[]]` — uma única solução, que é a grade vazia.

A matriz, o histórico e a grade de oferta serão fornecidos por meio de arquivos JSON. Caso o usuário não forneça o caminho dos arquivos, use `dados/matriz.json`, `dados/historico.json` e `dados/oferta.json` como caminho padrão. Anexei os arquivos para usar como referência de estrutura.

IMPORTANTE: O código deverá adotar o paradigma **imperativo**. Resumo: Algoritmos avançam mutando estado; a unidade de composição é o comando, não a expressão; nenhuma coleção é percorrida, filtrada, agregada, ordenada ou combinada por uma única chamada de biblioteca. Se é preciso visitar todos os elementos, o percurso é escrito à mão. 
Como as regras de saída exigem listas ordenadas, escreva um algoritmo de ordenação manualmente. O uso de bibliotecas como "sort" é proibido. Recursão é permitida.

Informações adicionais:
- **Pré-requisito é direto, não transitivo.** Uma disciplina está liberada quando *todos* os seus pré-requisitos diretos constam como aprovados no histórico. Não se sobe a cadeia.
- **"Maior" é maior número de disciplinas, não maior carga horária.** A carga horária é restrição, não objetivo: entre uma grade de 5 disciplinas somando 270 h e uma de 4 somando 300 h, vence a primeira, desde que ambas caibam no teto.
- **Empates não são desempatados.** Todas as soluções de tamanho máximo entram na resposta.
A única restrição da grade é conflito de horário e teto. Não é preciso verificar se uma disciplina e seu pré-requisito caem no mesmo semestre — pela regra acima, isso não acontece. 
```