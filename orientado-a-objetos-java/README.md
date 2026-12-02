# Orientado a objetos - Java

Responde "o que eu posso cursar?" a partir da matriz curricular, da oferta do semestre e do histórico
do aluno. Requer JDK 17 ou mais novo, sem bibliotecas externas.

## Como rodar

Os comandos devem ser executados dentro desta pasta.

Compilar:

```sh
javac --release 17 -encoding UTF-8 -d out src/rosetta/*.java src/rosetta/dominio/*.java src/rosetta/json/*.java src/rosetta/testes/*.java
```

Executar com os arquivos padrão (`dados/matriz.json`, `dados/oferta.json` e `dados/historico.json`):

```sh
java -cp out rosetta.Main
```

Executar com outros arquivos, informados **nesta ordem**: matriz, oferta e histórico.

```sh
java -cp out rosetta.Main dados/matriz.json dados/oferta.json dados/caso5_teto_reduzido.json
```

Medir cada pergunta (modo de medição): com a variável de ambiente `T2_BENCH` definida, o programa
não imprime a resposta do problema. Ele executa cada uma das quatro perguntas `T2_BENCH` vezes e
imprime os tempos, em segundos. Os caminhos dos arquivos funcionam como no modo normal.

```sh
T2_BENCH=1000 java -cp out rosetta.Main ../medicao/dados_ampliados/matriz_ampliada.json ../medicao/dados_ampliados/oferta_ampliada.json ../medicao/dados_ampliados/historico_ampliado.json
```

Saída: `run_count`, `media_ciclo`, `media_liberadas`, `media_bloqueadas`, `media_grades_maximas` e as
listas `runs_ciclo`, `runs_liberadas`, `runs_bloqueadas`, `runs_grades_maximas` (um tempo por execução).
Cada função é cronometrada isoladamente, após 100 execuções de aquecimento descartadas. A pergunta 4 inclui o cálculo das liberadas, como na versão em Python.
Se a matriz tiver ciclo, só `ciclo` é medido, e as outras médias saem `null` com listas vazias.
Um valor de `T2_BENCH` que não seja inteiro positivo encerra o programa com erro.

Testar os cinco casos do enunciado:

```sh
java -cp out rosetta.testes.Testes
```

| Caso | O que verifica | Matriz | Histórico |
|---|---|---|---|
| 1 | Dados base, teto de 240 h | `matriz.json` | `historico.json` |
| 2 | Ciclo de pré-requisitos | `caso2_ciclo.json` | `historico.json` |
| 3 | Aluno calouro | `matriz.json` | `caso3_historico_vazio.json` |
| 4 | Toda a oferta já cursada | `matriz.json` | `caso4_historico_completo.json` |
| 5 | Teto reduzido para 150 h | `matriz.json` | `caso5_teto_reduzido.json` |

Todos usam `oferta.json`. As respostas em `esperado/` seguem a seção 5 do enunciado.

## Saída

Um único JSON na saída padrão, com as chaves `ciclo`, `liberadas`, `bloqueadas` e `grades_maximas`.
Se a matriz tiver ciclo, `ciclo` traz o caminho e as outras três chaves são `null`.

## Estrutura

```
src/rosetta/
├── Main.java               argumentos, impressão e mensagens de erro
├── CarregadorDeDados.java  lê os arquivos e monta os objetos
├── dominio/                regras do problema
├── json/                   leitura e escrita de JSON
└── testes/                 compara os cinco casos com esperado/
```

| Classe | Responsabilidade |
|---|---|
| `Planejador` | Valida a matriz antes de responder sobre o aluno |
| `MatrizCurricular` | Guarda as disciplinas e detecta ciclos |
| `Disciplina` | Decide se está liberada e quais pré-requisitos faltam |
| `Aluno` | Sabe em quais disciplinas foi aprovado |
| `OfertaSemestre` | Separa as disciplinas liberadas das bloqueadas |
| `DisciplinaOfertada` | Une uma disciplina aos horários e detecta conflito |
| `Horario` | Um encontro (dia e turno) |
| `Grade` | Conjunto imutável de disciplinas, com a carga horária total |
| `BuscaDeGrades` | Encontra as maiores grades válidas |
| `RestricaoGrade` | Interface implementada por `TetoDeCargaHoraria` e `ConflitoDeHorario` |
| `Bloqueio` | Disciplina bloqueada e o que falta |
| `Relatorio` | Interface implementada por `RelatorioDeCiclo` e `RelatorioDeMatricula` |

## Como funciona

1. **Ciclo:** busca em profundidade pelos pré-requisitos, guardando o caminho atual. Ao reencontrar uma
   disciplina desse caminho, o ciclo é devolvido e nada mais é calculado.
2. **Liberadas:** disciplinas da oferta ainda não cursadas e com todos os pré-requisitos diretos aprovados.
3. **Bloqueadas:** as demais não cursadas, com todos os pré-requisitos diretos pendentes.
4. **Maiores grades:** busca com retrocesso que, para cada disciplina liberada, tenta incluí-la (se todas
   as restrições permitirem) e depois ignorá-la. Ramos que não alcançam o melhor tamanho são podados.
   Todos os empates são mantidos. O custo é exponencial no número de disciplinas liberadas.

## Orientação a objetos

- **Diga, não pergunte:** as decisões ficam nos objetos que têm os dados. `Disciplina` trata dos
  pré-requisitos e `Grade` trata de conflito e teto.
- **Polimorfismo:** `BuscaDeGrades` consulta cada `RestricaoGrade` sem saber qual é. O mesmo ocorre com
  `Relatorio` na impressão e com `ValorJson` no JSON.
- **Sem `instanceof` ou `switch` sobre tipo:** o único `switch` é sobre um caractere, no leitor de JSON.
  `Horario.equals` compara a classe por exigência do contrato de `equals`.
- **Empréstimo funcional:** Streams (`filter`, `map`, `allMatch`, `anyMatch`, `sorted`) percorrem as
  coleções com operações de alta ordem.

## Erros e decisões próprias

O programa encerra com código 1 e uma mensagem quando há: arquivo ilegível, JSON inválido, campo
obrigatório ausente, pré-requisito inexistente, disciplina repetida na matriz ou na oferta, disciplina
ofertada fora da matriz, carga horária não positiva ou teto negativo.

Códigos do histórico que não existem na matriz são ignorados. Havendo vários ciclos, é informado o
primeiro encontrado ao percorrer os códigos em ordem crescente.
