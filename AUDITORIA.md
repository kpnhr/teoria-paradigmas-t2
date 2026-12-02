# Auditoria da versão gerada por IA

**Código auditado:** `slop-golang/main.go` (Go), gerado pelo Google Gemini (modo Chat), sem edição. O prompt está no
`README.md` da mesma pasta. A auditoria não altera esse código.

## Resultado em uma linha
Passa em 4 dos 5 casos do enunciado. O caso 4 (aluno que já cursou toda a oferta) falha: a saída traz **duas** grades
vazias em vez de uma. Não encontrei outro defeito que dê resposta errada.

## Como foi auditada
Tudo isso é reproduzível com `python3 auditoria/rodar_auditoria.py` (precisa de Go).

1. **Os 5 casos do enunciado**, comparados com `saidas_esperadas.json`.
2. **800 entradas aleatórias** (matrizes de 1 a 9 disciplinas, com e sem ciclo, tetos de 0 a 240 h, horários
   conflitantes), comparadas com uma solução por força bruta escrita para isso. Nas matrizes com ciclo, conferi que o
   caminho devolvido existe de fato (cada código é pré-requisito do anterior e o último repete o primeiro).
3. **7 entradas fora do enunciado** (dados ausentes, repetidos ou inconsistentes), para observar suposições do código.
4. **Leitura do código** contra as oito categorias da seção 6.

Resultado numérico da execução usada aqui (pode variar um pouco conforme a versão do Python):

| Verificação | Resultado |
|---|---|
| Casos 1, 2, 3 e 5 | OK |
| Caso 4 | **DIVERGE** (`grades_maximas`) |
| Entradas com ciclo (178) | caminho sempre válido |
| Entradas sem ciclo (622) | 359 repetem a grade vazia; **0 outras divergências** |

## Defeito D1: grade vazia repetida quando o maior tamanho é 0

**Classificação:** terminação ou robustez (entrada vazia ou degenerada). **Secundária:** semântica do problema, pois a
resposta lista duas soluções onde só há uma, contrariando a regra "uma única solução, que é a grade vazia".

**Entrada que revela:** `dados/caso4_historico_completo.json` (nenhuma disciplina liberada). Também ocorre com qualquer
teto menor que toda carga horária liberada, por exemplo uma disciplina de 60 h e `teto_ch` de 30:

```
esperado: "grades_maximas": [[]]
obtido:   "grades_maximas": [[], []]
```

**Causa (mais precoce):** a busca começa com a resposta já preenchida com a grade vazia (linha 323,
`melhores := [][]string{make([]string, 0)}`) e, ao terminar um ramo, acrescenta toda grade de tamanho igual ao melhor
(linha 338, `if len(atual) == melhorTamanho`). Quando existe grade maior, o `melhores = make(...)` da linha 336 apaga a
semente e o problema some. Quando o maior tamanho é 0, a semente fica e o ramo "não incluir nada" a repete. Por isso os
casos 1, 3 e 5 passam e só o 4 falha.

**Verificador mais barato:** um **teste automatizado**. O caso 4 do enunciado (já em `saidas_esperadas.json`) revela o
defeito em uma execução.
- O **compilador** não pega: o código está bem tipado.
- A **revisão humana** pegaria, mas exige simular a entrada vazia e perceber a combinação da semente com o `==`.
- O **usuário em produção** veria um JSON válido e plausível; só quem contasse as soluções notaria o erro.

**Correção possível (não aplicada, o código fica intacto):** não semear `melhores`, ou só acrescentar quando
`len(atual) > 0 || len(melhores) == 0`.

## Observações que não contei como defeito
O enunciado não define o que fazer nestes casos e eles não afetam os 5 casos. Se o grupo preferir contá-los, a categoria
seria suposição não declarada (o modelo preencheu a lacuna em vez de perguntar).

| # | Entrada | O que o código faz | Linha |
|---|---|---|---|
| O1 | `teto_ch` ausente no histórico | assume teto 0 e não avisa | 25 |
| O2 | código ofertado que não está na matriz | ignora a disciplina | 242 |
| O3 | pré-requisito que não existe na matriz | a detecção de ciclo o ignora, mas a classificação o trata como pendente | 183, 250 |

Também sem tratamento: disciplina repetida na oferta (aparece duas vezes em `liberadas`) e pré-requisito repetido na
matriz (aparece duas vezes em `faltam`).

## As oito categorias
| Categoria | Encontrado? | Evidência |
|---|---|---|
| Erro de tipo | Não | Compila e roda; as estruturas de entrada e saída seguem o contrato |
| Erro de escopo ou vinculação | Não | As closures `dfs` e `backtrack` capturam variáveis de propósito, sem sombreamento |
| Fato inventado | Não | `flag`, `os`, `encoding/json` e `fmt` são usados como documentado |
| Efeito colateral ou aliasing | Não | `ordenarDisciplinas` altera a matriz de propósito; cada grade é copiada antes de guardar |
| Semântica do problema | Só como secundária de D1 | Pré-requisito direto, "maior" por contagem e empates estão corretos (800 entradas) |
| Terminação ou robustez | **D1** | Grade vazia duplicada |
| Complexidade | Não | Busca exponencial, inevitável aqui, com poda; matriz de 200 e oferta de 16 em cerca de 2 ms |
| Suposição não declarada | Só O1 a O3 | Fora do enunciado |

## Por que a IA acertou quase tudo
- O prompt trazia a especificação quase completa: formato fixo da saída, a ordem (ciclo primeiro), pré-requisito direto, "maior"
  por contagem, empates e até a regra do `[[]]`.
- Os algoritmos são clássicos: busca em profundidade com três estados e retrocesso com poda.
- Go e o estilo imperativo pedido combinam com esses algoritmos.

O ponto mais interessante: a regra do `[[]]` estava **escrita no prompt** e a IA a implementou mal. Nenhum compilador
detecta isso; só o teste do caso 4, que é o tipo de defeito que o enunciado descreve na seção 6, em que o compilador não
enxerga o que está errado.

## Relação com o dado da aula 05
O código compila na primeira tentativa, então não entra na população dos 94% que falham no sistema de tipos. O único
defeito é de comportamento em entrada degenerada, fora do alcance do compilador.
