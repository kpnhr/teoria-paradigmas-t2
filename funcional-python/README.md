# Funcional - Python

Versão **funcional** do trabalho T2 · Rosetta de Paradigmas (CC0114 · Teoria e Paradigmas de Linguagens de Programação · UNIFAP).

Dados a matriz curricular, o histórico do aluno e a oferta do próximo semestre, o programa responde a quatro perguntas e imprime um único JSON na saída padrão:

1. A matriz curricular tem ciclo de pré-requisitos? (e qual é o caminho do ciclo)
2. Quais disciplinas o aluno está liberado a cursar?
3. Quais estão bloqueadas, e quais pré-requisitos diretos faltam?
4. Quais são as maiores grades possíveis, sem conflito de horário e dentro do teto de carga horária?

## Requisitos

- **Python 3** — desenvolvido e testado com Python 3.14. [Download](https://www.python.org/downloads/).
- **Nenhuma biblioteca externa**: só a biblioteca padrão (`json`, `sys`, `pathlib`, `subprocess`, `argparse`, `statistics` e afins). Não é preciso rodar `pip install`.

Para conferir a instalação:

```
python --version
```

No Linux e no macOS o comando costuma ser `python3`. No Windows, se `python` não for reconhecido, tente `py`.

## Estrutura dos arquivos

```
funcional-python/
├── main.py             # lê os argumentos, chama o núcleo puro e imprime o JSON
├── dados.py            # leitura dos arquivos JSON
├── modelos.py          # tipos imutáveis do domínio (Disciplina, OfertaDisciplina)
├── validacao.py        # pergunta 1: detecção de ciclo
├── calculos.py         # perguntas 2 e 3: liberadas e bloqueadas
├── grade.py            # pergunta 4: maiores grades
├── rodar_testes.py     # roda os 5 casos pela linha de comando e compara com o gabarito
├── dados/              # entradas e saidas_esperadas.json fornecidos (não alterar)
└── medicao/            # gerador da matriz ampliada e scripts de medição de desempenho
```

## Teste manual

Para usar os dados padrão (caso 1), execute dentro desta pasta:

```
python main.py
```

Para usar outros arquivos de entrada, passe os caminhos **nesta ordem**:

```
python main.py [matriz.json] [oferta.json] [historico.json]
```

| Posição | Conteúdo | Padrão |
|---|---|---|
| 1 | JSON com a matriz curricular | `dados/matriz.json` |
| 2 | JSON com as disciplinas ofertadas | `dados/oferta.json` |
| 3 | JSON com o histórico do aluno e o teto de carga horária | `dados/historico.json` |

Os argumentos são posicionais: para trocar só o histórico, passe os três caminhos.

Ex.: `python main.py dados/matriz.json dados/oferta.json dados/caso3_historico_vazio.json`

A pasta `dados/` é procurada ao lado do `main.py` e, se não existir, um nível acima.

Comandos para os cinco casos da bateria de testes:

```
python main.py
python main.py dados/caso2_ciclo.json dados/oferta.json dados/historico.json
python main.py dados/matriz.json dados/oferta.json dados/caso3_historico_vazio.json
python main.py dados/matriz.json dados/oferta.json dados/caso4_historico_completo.json
python main.py dados/matriz.json dados/oferta.json dados/caso5_teto_reduzido.json
```

| Caso | O que verifica |
|---|---|
| 1 | dados do enunciado, teto de 240 h |
| 2 | matriz com ciclo: o programa reporta o ciclo e não responde as demais perguntas |
| 3 | aluno calouro (histórico vazio): disciplinas com mais de um pré-requisito faltando |
| 4 | aluno que já cursou toda a oferta: conjunto vazio (`[]` e `[[]]`) |
| 5 | teto reduzido para 150 h: o teto é a restrição ativa |

## Testes automatizados

```
python rodar_testes.py
```

Executa o `main.py` em cada um dos cinco casos, como no teste manual, e compara a saída com o `saidas_esperadas.json`. Resultado esperado:

```
caso1 OK
caso2 OK
caso3 OK
caso4 OK
caso5 OK

5 de 5 casos batem com o gabarito.
```

Se um caso divergir, aparece `DIVERGE`; se o programa quebrar, aparece `ERRO` com a última linha da mensagem do Python. O código de saída é `0` quando todos passam e `1` caso contrário. O `saidas_esperadas.json` é procurado dentro de `dados/`, ao lado do script e um nível acima.

Você também pode usar a [extensão Python do VS Code](https://code.visualstudio.com/docs/languages/python) para executar os arquivos e depurá-los com pontos de parada (`F5`), por exemplo na recursão de `validacao.py`.

## Medição de desempenho

A pasta `medicao/` tem o gerador da matriz ampliada e os scripts que medem esta versão. Para gerar os dados e rodar as duas medições, execute dentro desta pasta:

```
python medicao/executar_medicoes.py
```

O comando gera os arquivos em `medicao/dados_ampliados/`, faz a medição fria e a quente e grava as amostras brutas em `medicao/resultados/medicao_AAAAMMDD_HHMMSS.json`.

| Regime | Como é medido |
|---|---|
| Frio (ponta a ponta) | 20 execuções, cada uma em um processo Python novo: inclui a inicialização do interpretador, a leitura dos JSON, os cálculos e a saída |
| Quente (em regime) | dados carregados uma única vez; as quatro perguntas rodam 1.000 vezes no mesmo processo; as 100 primeiras iterações são descartadas e as 900 restantes são cronometradas uma a uma |

Em cada regime são reportados mediana, mínimo, primeiro quartil (Q1), terceiro quartil (Q3) e intervalo interquartil (IQR).

Opções do `executar_medicoes.py`:

| Opção | Padrão | Observação |
|---|---|---|
| `--disciplinas` | 200 | tamanho da matriz ampliada |
| `--oferta` | 12 | de 1 a 16: a pergunta 4 é exponencial no tamanho da oferta |
| `--repeticoes-frias` | 20 | mínimo de 20 |
| `--iteracoes-quentes` | 1000 | exatamente 1000 |
| `--aquecimento` | 100 | iterações iniciais descartadas |

Para gerar somente os dados ampliados:

```
python medicao/gerar_matriz.py
python medicao/gerar_matriz.py --disciplinas 200 --oferta 16
```

A matriz ampliada é uma cadeia sintética de pré-requisitos, sem ciclos, e fica separada dos dados do enunciado. Os tempos comparam **implementações** (aqui, o CPython), não paradigmas, e o arnês mede apenas esta versão. Mais detalhes em `medicao/README.md`.

## Formato da saída

Um único JSON com exatamente quatro chaves:

```json
{
  "ciclo": null,
  "liberadas": ["CC0104", "CC0110", "..."],
  "bloqueadas": [{"codigo": "CC0106", "faltam": ["CC0104"]}],
  "grades_maximas": [["CC0104", "CC0112", "CC0114", "CC0115"]]
}
```

- A validação roda primeiro. Se houver ciclo, `ciclo` recebe o caminho (por exemplo `["CC0106", "CC0109", "CC0106"]`) e as outras três chaves ficam `null`.
- Todas as listas são ordenadas. Conjunto vazio é lista vazia; sem nenhuma grade possível, `grades_maximas` é `[[]]`.
- "Maior grade" é o maior **número de disciplinas**, e todos os empates são listados.

## Como o paradigma funcional foi aplicado

- **Núcleo puro, casca impura.** `validacao.py`, `calculos.py`, `grade.py` e `montar_saida` (em `main.py`) são funções puras. As partes impuras ficam na fronteira: ler os arquivos (`dados.py`) e imprimir o JSON (`main()`).
- **Imutabilidade.** O domínio usa `NamedTuple`, `tuple` e `frozenset`; nenhuma coleção é alterada depois de criada.
- **Sem laços e sem reatribuição.** Não há `for` nem `while` nos arquivos da solução: a travessia do grafo e a busca em subconjuntos são recursivas, e as transformações de coleções usam `map`, `filter`, `sum` e `sorted`.
- **Estado passado adiante.** Na detecção de ciclo, o caminho atual (`pilha`) e o conjunto de disciplinas já concluídas (`concluidos`) viajam como argumentos e retorno, em vez de uma variável alterada no lugar.
- **Recursão.** O Python não faz otimização de chamada de cauda. Com os dados do enunciado e com a matriz ampliada de 200 disciplinas (uma cadeia de pré-requisitos) não foi necessário alterar o limite de recursão padrão.

## Uso de IA

O uso de assistente de IA no desenvolvimento desta versão está declarado no `USO-DE-IA.md`, na raiz do repositório.
