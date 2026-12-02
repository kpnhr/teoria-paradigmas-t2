# ANALISE — Comparação dos paradigmas (seção 7)

Três implementações do mesmo problema: **imperativa (Go)**, **funcional (Python)** e **orientada a objetos (Java 17)**. Os números abaixo vêm de scripts versionados em `medicao/`; onde há `PREENCHER`, o dado depende de uma pessoa ou da máquina do grupo.

> Legenda de origem: **[repo]** = reproduzível com `make` ou com os scripts do repositório; **[sandbox]** = medido em ambiente de desenvolvimento do autor do texto, deve ser re-executado na máquina do grupo antes da entrega.

---

## 1. Legibilidade

### 1.1 Linhas que respondem às quatro perguntas

Contagem lógica (sem comentários, linhas em branco, leitura de arquivo, declarações de tipo e impressão), por `python3 medicao/metricas_legibilidade.py` **[repo]**. Auxiliares compartilhados entre perguntas são contados uma vez no total.

| Versão | P1 ciclo | P2 liberadas | P3 bloqueadas | P4 grades | **Total** | Estrutura fora da conta | Total com estrutura |
|---|---:|---:|---:|---:|---:|---:|---:|
| Imperativa (Go) | 18 | 39 | 57 | 97 | **185** | 47 | 232 |
| Funcional (Python) | 30 | 29 | 30 | 43 | **110** | 8 | 118 |
| OO (Java) | 24 | 12 | 21 | 50 | **97** | 83 | 180 |

Leitura: o ranking muda conforme se conta a estrutura. Em Java, a classe e o `record` carregam as regras (por isso 83 linhas de estrutura): o código das perguntas encolhe porque parte do problema foi para a declaração dos tipos. Contar só um dos dois lados favoreceria Java ou Python artificialmente; por isso as duas colunas estão na tabela.

### 1.2 Medida estrutural (multilinguagem)

Profundidade máxima de aninhamento e complexidade ciclomática da função mais complexa, por pergunta:

| Versão | Aninhamento máx. (P1/P2/P3/P4) | Complexidade máx. (P1/P2/P3/P4) |
|---|---|---|
| Go | 4 / 4 / 2 / 3 | 7 / 9 / 5 / 9 |
| Python | 1 / 2 / 2 / 2 | 3 / 2 / 2 / 2 |
| Java | 2 / 0 / 0 / 2 | 5 / 2 / 2 / 4 |

A função mais complexa de cada versão é `ListarMatsLiberadas` / `buscarGradesMaximas` (Go, 9), `visitar` (Python, 3) e `MatrizCurricular.percorrer` (Java, 5 na P1). Em Go o aninhamento 4 vem do cruzamento disciplina × pré-requisito × histórico (três laços e um `if`); em Java a P2 e a P3 têm aninhamento 0 porque a decisão virou o método `estaLiberadaPara` de `Disciplina`.

Limite da métrica: a complexidade ciclomática de Python (2–3) é baixa em parte porque a complexidade foi deslocada para a **recursão** (`visitar` ↔ `visitar_prerequisitos`), que essa métrica não enxerga.

### 1.3 Teste de leitura com terceiros

`PREENCHER (pessoa, não máquina)` — a seção 7 exige que **uma pessoa de outro trio** leia as três versões em ordem sorteada.

| Campo | Valor |
|---|---|
| Leitor(a) | PREENCHER |
| Ordem sorteada (como e por quem) | PREENCHER |
| Tempo por versão | Go: PREENCHER · Python: PREENCHER · Java: PREENCHER |
| O que entendeu errado (por versão) | PREENCHER — este é o dado mais valioso, registre literalmente |

Não preencher com estimativa: sem o teste, este item deve ficar declarado como **não realizado** em vez de inventado.

---

## 2. Expressividade

Para cada pergunta: quanto é o problema e quanto é mecanismo.

### P1 — Ciclo de pré-requisitos

- **Go**: o laço de DFS, a pilha e o marcador de visitados são escritos à mão. O mecanismo (controle de estado) ocupa mais que a regra ("achei um código que já está na pilha").
- **Python**: a mesma DFS sem estado mutável obriga a **carregar** `pilha` e `concluidos` como argumentos e devolver `(ciclo, concluidos_novos)` a cada chamada. A recursão mútua `visitar` / `visitar_prerequisitos` substitui o `for`: o laço virou recursão sobre `prerequisitos[1:]`.
- **Java**: `percorrer` usa o caminho e o conjunto de concluídas mutáveis, escondidos dentro de `MatrizCurricular`. É a P1 em que OO fica **menos** expressivo: não há objeto natural para "um passeio no grafo", então o código é o da versão imperativa dentro de uma classe.

```python
# Python (funcional) — trecho
def visitar(codigo, mapa, pilha, concluidos):
    if codigo in pilha:
        return pilha[pilha.index(codigo):] + (codigo,), concluidos
    if codigo in concluidos:
        return None, concluidos
    prerequisitos = prerequisitos_de(codigo, mapa)
    return visitar_prerequisitos(prerequisitos, mapa, pilha + (codigo,), concluidos, codigo)
```

```java
// Java (OO) — trecho
int inicio = caminho.indexOf(atual);
if (inicio >= 0) {
    List<String> ciclo = new ArrayList<>(caminho.subList(inicio, caminho.size()));
    ciclo.add(atual);
    return Optional.of(List.copyOf(ciclo));
}
caminho.add(atual);
for (String preRequisito : disciplinas.get(atual).preRequisitos()) { ... }
```

### P2 — Disciplinas liberadas

A pergunta é um **filtro** sobre a oferta. Aqui a diferença de expressividade é máxima:

```python
# Python: a operação "filtrar e ordenar" veio pronta
return tuple(sorted(filter(
    lambda codigo: not faltantes(codigo, mapa, historico),
    candidatas(oferta, historico),
)))
```

```java
// Java: o filtro vem do stream; a regra mora em estaLiberadaPara
return itens.stream().filter(i -> i.estaLiberadaPara(aluno)).toList();
```

```go
// Go: ~25 linhas — laço sobre a matriz, laço sobre pré-requisitos,
// laço sobre o histórico, contador "cursou", comparação pre_l == cursou,
// e ordenarStrings (insertion sort escrito à mão, por exigência da seção 4).
for i := 0; i < len(matriz.Disciplinas); i++ { ... for j ... { for k ... { cursou++ ... } } }
```

Em Python e Java o "o quê" ocupa a linha inteira; em Go o "como" (contador, `break`, três laços) domina. Parte desse custo foi **imposta pela seção 4** (sem `sort`/`filter` de biblioteca), não pelo paradigma — ver §3.4.

### P3 — Bloqueadas

Mesma estrutura de P2 com o complemento: Python filtra o par `(codigo, faltantes)` com `faltantes` não vazio; Java compõe `estaPendentePara && !estaLiberadaPara` e mapeia para `bloqueioPara`; Go reusa `ListarMatsLiberadas` e uma `blacklist` deduplicada (`dedupe(append(mats_lib, historico.Aprovadas...))`) para subtrair — mecanismo de conjuntos montado à mão.

### P4 — Maiores grades (a pergunta intratável)

É a pergunta onde o **problema** é maior que qualquer mecanismo: enumerar subconjuntos compatíveis (teto de CH, sem choque de horário) e reter os maximais.

- **Go**: backtracking com índice, fatia mutável e poda; 97 linhas contando os auxiliares.
- **Python**: `_subconjuntos_validos` **enumera todos** os subconjuntos válidos e depois `encontrar_maiores_grades` filtra os maximais — expressivo (43 linhas) mas sem poda, o que cobra preço na medição (§3.3).
- **Java**: `BuscaDeGrades` aplica `RestricaoGrade` (`TetoDeCargaHoraria`, `ConflitoDeHorario`) por polimorfismo — as restrições são objetos, e acrescentar uma regra nova é criar uma classe, sem editar a busca. É onde OO se paga: P4 tem 14 funções, mas cada uma é pequena e uma só.

**Síntese**: onde a linguagem deu a operação pronta (`filter`, `sorted`, streams, conjuntos), a versão encolheu; onde foi preciso construí-la (Go sem biblioteca; DFS imutável em Python), o mecanismo passou a ocupar mais linhas que o problema.

---

## 3. Desempenho

### 3.1 O que é comparado — e o que não é

A seção 7 avisa: este eixo compara **implementações** (Go compilado, JVM com JIT, CPython interpretado), não paradigmas. Uma diferença só é atribuída ao paradigma quando se aponta o mecanismo; §3.4 e §3.5 tentam isso.
Nota de método: o Go foi medido depois de uma correção que removeu cálculo redundante entre perguntas; antes disso, os tempos de P2 e P3 estavam inflados por esse motivo.

### 3.2 Medição ponta a ponta (frio) e em regime (quente)

Gerado por `make bench` — colar aqui a tabela impressa (20 execuções frias; 1000 iterações quentes, com 100 de aquecimento descartadas; mediana, mínimo e IQR). Todos os valores estão em milissegundos (ms).

**Resultados gerais:**

| Versão | Frio: mediana | Frio: mín. | Frio: IQR | Quente (ciclo): mediana | Quente: mín. | Quente: IQR |
|---|---:|---:|---:|---:|---:|---:|
| Go | 16.0532 | 14.4355 | 4.0019 | 11.5637 | 11.2150 | 0.3480 |
| Python | 26.3752 | 24.6385 | 2.3394 | 0.4234 | 0.3974 | 0.0162 |
| Java | 75.0651 | 68.1017 | 6.3523 | 0.0439 | 0.0153 | 0.0183 |

**Resultados detalhados do regime quente:**

| Versão | Métrica | Mediana | Mínimo | Q1 | Q3 | IQR |
|---|---|---:|---:|---:|---:|---:|
| Go | Ciclo | 11.5637 | 11.2150 | 11.4298 | 11.7778 | 0.3480 |
| Go | Liberadas | 0.0122 | 0.0110 | 0.0120 | 0.0125 | 0.0005 |
| Go | Bloqueadas | 0.0582 | 0.0571 | 0.0578 | 0.0593 | 0.0015 |
| Go | Grades máximas | 0.0601 | 0.0570 | 0.0591 | 0.0627 | 0.0036 |
| Python | Ciclo | 0.4234 | 0.3974 | 0.4175 | 0.4337 | 0.0162 |
| Python | Liberadas | 0.0236 | 0.0215 | 0.0229 | 0.0243 | 0.0014 |
| Python | Bloqueadas | 0.0224 | 0.0207 | 0.0219 | 0.0226 | 0.0007 |
| Python | Grades máximas | 1.3173 | 1.2307 | 1.2937 | 1.3378 | 0.0441 |
| Java | Ciclo | 0.0439 | 0.0153 | 0.0319 | 0.0501 | 0.0183 |
| Java | Liberadas | 0.0090 | 0.0040 | 0.0051 | 0.0165 | 0.0113 |
| Java | Bloqueadas | 0.0052 | 0.0040 | 0.0050 | 0.0055 | 0.0004 |
| Java | Grades máximas | 0.2798 | 0.0867 | 0.0926 | 0.3344 | 0.2418 |

Dados brutos: `medicao/resultados/*.json`. Máquina, versões de Go/Python/Java e SO: `PREENCHER`.

Como interpretar (mecanismo, não só número):
- **Frio**: o tempo é dominado pelo *startup* — binário nativo (Go) contra carga de classes da JVM contra inicialização do interpretador. É o regime em que o modelo de implementação aparece.
- **Quente**: só aqui "aquecimento" tem sentido, porque o JIT do Java compila em camadas **dentro de um processo**; rodar o programa dez vezes no terminal nunca o aquece.

**Confundidor corrigido na medição de Go.** Na primeira versão, `ListarMatsLiberadas` e `ListarMatsBloqueadas` chamavam `DetectarCiclo` internamente, então cronometrar a P2 ou a P3 em Go medi também a P1 (e a P3 repetia a P2). O código foi corrigido e cada pergunta agora é cronometrada isoladamente, como em Python e Java. Os números abaixo são da versão corrigida; os da versão anterior foram descartados por não serem comparáveis.

### 3.3 Escala: a P4 é exponencial, as outras são lineares

Matriz ampliada para 200 disciplinas com oferta ≤ 16 (`medicao/gerar_matriz.py`), conforme a seção 7. Mediana quente da P4, variando só o tamanho da oferta **[sandbox, 300 iterações quentes]**:

| Oferta | Python (ms) | Java (ms) | Razão Py/Java |
|---:|---:|---:|---:|
| 4 | 0,0436 | 0,0219 | 2,0× |
| 8 | 0,1528 | 0,0956 | 1,6× |
| 12 | 1,2223 | 0,3852 | 3,2× |
| 16 | 12,3751 | 0,5621 | 22× |

Dois fatos:
1. **O crescimento com a oferta domina qualquer diferença de linguagem**: de oferta 4 a 16, Python cresce ≈ 284× e Java ≈ 26×. Ampliar a oferta além de 16 faria a busca não terminar; mediríamos explosão combinatória, não linguagem.
2. **A razão Py/Java explode (2× → 22×) por causa do algoritmo, não só da linguagem**: a versão Python enumera todos os subconjuntos válidos antes de filtrar os maximais. É um confundidor de projeto, tratado no §3.4.

Assim, três perguntas são lineares no tamanho da entrada (P1, P2, P3) e uma é intratável no pior caso (P4). **Essa assimetria é a principal característica do problema** e é ela, não o paradigma, que decide onde o tempo vai.

### 3.4 Isolando o paradigma: mesma linguagem, dois estilos **[sandbox]**

`medicao/experimentos/python_mesma_linguagem.py` implementa em Python a P4 nas duas formas, com a mesma interface e verificando que a saída coincide:

| Variante | Custo relativo |
|---|---:|
| Funcional (imutável, recursão, enumera tudo) | 1× |
| Imperativa (laços, mutação), **mesmo algoritmo** | ≈ 0,40–0,43× (≈ 2,3–2,5× mais rápida) |
| Imperativa com poda | mais ≈ 1,8–2,5× sobre a anterior |

Mecanismo: o custo do estilo funcional em CPython vem de **copiar** (`pilha + (codigo,)`, `frozenset | {...}`, fatias `prerequisitos[1:]`) e de chamadas de função/`lambda` onde o laço usaria uma instrução; e CPython **não** otimiza recursão de cauda. A poda é um ganho **algorítmico**, independente de paradigma — e a versão funcional poderia tê-la também.

Conclusão honesta: dentro de CPython, o estilo funcional custa cerca de 2,3–2,5× no mesmo algoritmo; isso é um efeito de paradigma *nesta implementação*, não uma lei do paradigma (em Haskell/OCaml a conta seria outra). A diferença Py/Java do §3.3 mistura três efeitos — interpretador × JIT, funcional × imperativo e enumeração total × poda — e **não pode ser creditada ao paradigma**.

### 3.5 Quanto da verbosidade do Go veio das regras da seção 4 **[sandbox]**

`medicao/experimentos/go_biblioteca_padrao.py` reescreve as funções de Go usando as construções proibidas (`sort`, `slices`, `strings`…) em uma cópia sem a CLI, e roda os testes `main_test.go` sobre a cópia: **185 → 140 linhas (≈ −24%)** com os testes passando. Ou seja, cerca de um quarto da verbosidade da versão imperativa é imposição da regra "sem biblioteca de ordenação/filtro", não do paradigma. Mesmo assim, a versão imperativa continua maior que as outras duas: o restante (≈ 140 contra 110 e 97) é mecanismo de laço e contagem manual.

### 3.6 Limite de recursão **[sandbox]**

A versão funcional usa recursão em vez de laço. Em CPython, uma cadeia de pré-requisitos com ≈ 497 disciplinas já estoura o limite padrão (1000 quadros, dois por nível de DFS); em Java, a mesma DFS suportou ≈ 9 921 (pilha padrão da JVM). Go não foi testado aqui (`PREENCHER` se for relevante). A matriz de 200 disciplinas cabe em ambos, mas uma matriz curricular real em cadeia longa quebraria a versão funcional sem `sys.setrecursionlimit` ou uma reescrita iterativa. Isso é um custo concreto do paradigma na implementação escolhida.

### 3.7 Ameaças à validade

- Máquina compartilhada/ruído: por isso mediana, mínimo e IQR em vez de média.
- Python mede com `time.time()` no harness do T2_BENCH; Java com `System.nanoTime()` — resoluções diferentes, ambas adequadas para tempos ≫ 1 µs, mas não idênticas.
- O frio inclui `startup`; o quente exclui. Não somar nem comparar entre colunas.
- Entradas pequenas (dados do enunciado) deixam o frio dominado por startup; por isso a matriz ampliada.
- Antes da correção do Go, as medições de P2 e P3 incluíam trabalho de outras perguntas. Qualquer número antigo de Go por pergunta deve ser descartado.

---

## 4. Conclusão (≤ meia página)

**Qual paradigma foi mais adequado?** Para *este* problema, o **orientado a objetos** foi o que melhor expressou as regras: o teto de carga horária e o conflito de horário viraram objetos intercambiáveis (`RestricaoGrade`), P2/P3 viraram um método de `Disciplina`, e o código das perguntas ficou o menor (97 linhas contra 110 e 185). O **funcional** ficou muito próximo em tamanho e foi o mais legível nas perguntas-filtro (P2/P3), mas pagou em P1 (estado carregado como argumento), em desempenho dentro de CPython (≈ 2,3–2,5× no mesmo algoritmo) e em limite de recursão. O **imperativo** foi o mais verboso e o mais complexo por função, e ≈ 24% dessa verbosidade vem da regra de não usar biblioteca, não do paradigma.

**O que mudaria a resposta:**
1. **Tamanho das entradas da P4.** Com oferta > 16 o problema é de algoritmo (poda, limites, heurística), e o paradigma deixa de importar; qualquer um perde para uma busca exponencial.
2. **A regra de "sem biblioteca" da seção 4.** Sem ela, o imperativo cai de 185 para ≈ 140 linhas e a distância para os outros diminui.
3. **A implementação.** Funcional em Haskell/OCaml, ou Python com iteração em vez de recursão, mudaria o §3.4; e a diferença entre Go e as demais versões na P2/P3 depende de cada pergunta estar medida isoladamente (corrigido, ver §3.2).
4. **O que cresce no futuro.** Se aparecerem novas restrições de grade (nova regra), OO leva vantagem (nova classe, sem tocar na busca). Se o que cresce é o número de transformações sobre dados (filtros novos), funcional leva vantagem. Se só a velocidade em startup importa, o binário Go.

Limitação assumida: o teste de leitura com terceiros (§1.3) e a tabela de desempenho (§3.2) dependem de execução do grupo; sem eles, a conclusão de legibilidade se apoia só nas métricas objetivas.

---

## 5. Reprodutibilidade e autoria

| Item | Como reproduzir |
|---|---|
| Métricas de legibilidade | `python3 medicao/metricas_legibilidade.py` |
| Frio + quente + estatística | `make bench` (ver `medicao/README.md`) |
| Experimento mesma linguagem (Python) | `python3 medicao/experimentos/python_mesma_linguagem.py` |
| Experimento biblioteca padrão (Go) | `python3 medicao/experimentos/go_biblioteca_padrao.py` |
| Escala da P4 por tamanho de oferta | `python3 medicao/executar_medicoes.py --impl oo --impl funcional --oferta N --iteracoes-quentes 300` |

**Autoria:** quem escreveu cada seção e quem revisou — `PREENCHER pelo grupo`. Este documento foi redigido com apoio de IA a partir das medições acima; os números marcados **[sandbox]** devem ser re-executados na máquina do grupo, e o teste de leitura (§1.3) é trabalho humano. Declarar esse uso em `USO-DE-IA.md`.
