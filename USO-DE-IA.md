# Imperativo (Go)
A lógica de ordenação, a implementação do teto de carga horária e os testes sintéticos 
foram gerados por IA (Gemini 4 Neon High, sessão Antigravity). O restante do código foi
escrito à mão. 

Para fins de auditoria, código gerado por IA nessa implementação foi adicionado
com o prefixo `[slop]` na mensagem de commit. Tais commits incluem exclusivamente
alterações realizadas pela IA.

<details>
<summary>Prompt usado</summary>

```
O programa contido nesse projeto é um CLI que, dada a matriz curricular de um curso, o histórico de um aluno e a oferta de disciplinas do próximo semestre, imprime um JSON com exatamente as seguintes chaves:
\```
{
  "ciclo":          null  ou  ["CC0106", "CC0109", "CC0106"],
  "liberadas":      ["CC0104", "CC0110", ...],
  "bloqueadas":     [ {"codigo": "CC0106", "faltam": ["CC0104"]}, ... ],
  "grades_maximas": [ ["CC0104","CC0112","CC0114","CC0115"], ... ]
}
\```
Essas chaves respondem as seguintes perguntas:
- **A matriz curricular é válida?** Uma matriz com ciclo de pré-requisitos — A exige B, que exige A — é erro de cadastro. Antes de usar a matriz curricular, verifique se existem ciclos. (Chave: `ciclo`)
- **Quais disciplinas o aluno está liberado a cursar?** As que estão na oferta, que ele ainda não cursou, e cujos pré-requisitos **diretos** ele já cumpriu. (Chave: `liberadas`)
- **Quais estão bloqueadas, e por quê?** Para cada disciplina da oferta que ele não pode cursar, listar todos os pré-requisitos diretos não cumpridos, em ordem crescente de código. Não basta dizer "bloqueada", e não basta citar um quando faltam dois. (Chave: `bloqueadas`)
- **Qual é a maior grade possível?** O conjunto de disciplinas liberadas com o maior número de disciplinas que não tenha nenhum conflito de horário e cuja soma de carga horária caiba no teto. Se houver empate no número de disciplinas, liste todas as soluções empatadas. (Chave: `grades_maximas`)

Mais detalhes sobre o funcionamento podem ser encontrados lendo os testes ([main_test.go](file;file://./teoria-paradigmas-t2/imperativo-golang/main_test.go)) e as saídas esperadas ([saidas_esperadas.json](file;file://./teoria-paradigmas-t2/imperativo-golang/dados/saidas_esperadas.json)). 

As regras de saída são:
1. **A validação de ciclo deve sempre rodar primeiro.** Se houver ciclo, a chave "ciclo" deverá conter o caminho que o gerou e todas as outras chaves deverão ser null.
2. **Toda lista é ordenada.** Códigos em ordem crescente dentro de cada lista; "bloqueadas" ordenada por codigo; "grades_maximas" em ordem lexicográfica entre as grades.
3. **Conjunto vazio é lista vazia**, não null e não ausência da chave. Quando não há nenhuma grade possível, "grades_maximas" é `[[]]` — uma única solução, que é a grade vazia.

IMPORTANTE: Qualquer alteração ao código deverá aderir ao paradigma **imperativo**. Resumo: Algoritmos avançam mutando estado; a unidade de composição é o comando, não a expressão; nenhuma coleção é percorrida, filtrada, agregada, ordenada ou combinada por uma única chamada de biblioteca. Se é preciso visitar todos os elementos, o percurso é escrito à mão. Recursão é permitida.

[/plan](slashCommand;plan) A segunda regra (ordenação de listas) e a verificação de teto de carga horária não foi implementada ainda, causando a falha de alguns testes. Implemente-a e valide sua implementação com os testes do projeto.

Detalhes adicionais:
- **"Maior" é maior número de disciplinas, não maior carga horária.** A carga horária é restrição, não objetivo: entre uma grade de 5 disciplinas somando 270 h e uma de 4 somando 300 h, vence a primeira, desde que ambas caibam no teto.
- **Empates não são desempatados.** Todas as soluções de tamanho máximo entram na resposta.
A única restrição da grade é conflito de horário e teto. Não é preciso verificar se uma disciplina e seu pré-requisito caem no mesmo semestre — pela regra acima, isso não acontece. 
```
</details>

# Funcional (Python)
## ChatGPT

Usado para entender as regras do paradigma funcional, organizar as pastas, criar um guia dos arquivos e corrigir e otimizar código. As sugestões de uma das ferramentas tiveram muitas falhas e quebraram regras do enunciado, e o desenvolvimento seguiu com o Claude.
**Gerou:** a primeira versão dos arquivos (`calculos`, `grade`,), o `rodar_testes.py`, o `README.md` e um roteiro passo a passo.
- **Reescritos pelo autor, com orientação:** `modelos.py`, `dados.py`, `validacao.py` e `main.py`.
- **Aceitos sem mudar a lógica:** `calculos.py`, `grade.py` e `rodar_testes.py`.
- **Corrigido:** nomes de campos do JSON ajustados ao formato oficial; compreensões trocadas por `map`/`filter` (regra "sem laços"); listas temporárias trocadas por tuplas; busca da pasta `dados/`; erros de nome e de import (`OfertaDisciplina`, `_visitar`, `mapa_disciplinas`); função duplicada em `validacao.py`; `main()` que faltava no `main.py`.

## Pasta `medicao/`

Gerada inteiramente por IA (**[preencher: ferramenta]**). O autor não escreveu esse código. O arnês foi executado e os resultados ficaram em `medicao/resultados/`.

## Verificação

`python rodar_testes.py` dá 5 de 5 casos. Análise automática dos seis arquivos da solução: sem `for`, `while`, compreensões, métodos que alteram coleção ou reatribuição. O `main.py` também roda na matriz de 200 disciplinas sem alterar o limite de recursão.



# Orientado a objetos (Java)
O código Java dessa implementação foi gerado por IA (Claude Sonnet 5.5, via chat). Isso 
inclui o domínio, a leitura e escrita de JSON, os testes, as saídas em `esperado/` 
(transcritas do enunciado) e o `README.md` da pasta.

Na medição, foram gerados por IA o `executar_java.py`, o `MedicaoQuente.java`, o ajuste no 
`CarregadorDeDados.java` e o `README.md` de `medicao/`. O `gerar_matriz.py` e o 
`estatisticas.py` são cópias do arnês de medição já existente no grupo.

A organização das pastas foi adaptada ao padrão do grupo. Os cinco casos de teste e a medição 
foram executados em máquina de um integrante.

<details>
<summary>Resumo dos pedidos feitos à IA</summary>

Os pedidos abaixo são um resumo, não a transcrição literal dos prompts.

- **Código:** análise de um projeto de teste (não incluído no repositório) em relação aos critérios de orientação a objetos do enunciado, correção dos problemas encontrados e conversão para Java.
- **README:** elaboração do `README.md` da pasta, descrevendo execução, estrutura e funcionamento.
- **Medição:** adaptação do arnês de medição do grupo (Python) para a versão em Java, com regimes frio e quente, ajustada à organização de pastas do grupo.
</details>

### Medição, auditoria e análise comparativa (apoio de IA)

**Ferramenta:** Claude (Anthropic), em conversa de chat, com execução de código em ambiente de desenvolvimento.

**Onde a IA foi usada:**

1. **Harness de medição unificado** (`Makefile`, `testar.py`, `implementacoes.py`, `medicao/executar_medicoes.py`, `medicao/estatisticas.py`, `medicao/gerar_matriz.py`, `medicao/README.md`): a IA escreveu os scripts que rodam as três implementações (Go, Python e Java) com a mesma interface, comparam as saídas com o gabarito (`make test`) e medem os regimes frio e quente (`make bench`). Também implementou o modo `T2_BENCH` na versão Java, que imprime o JSON de tempos em vez da resposta.
2. **`AUDITORIA.md` e `auditoria/rodar_auditoria.py`**: a IA analisou a versão gerada por IA (`slop-golang/`), apontou o defeito encontrado na construção das grades (grade vazia duplicada) e redigiu a tabela das 8 categorias de erro. O código da pasta `slop-golang/` não foi alterado.
3. **`ANALISE.md` e scripts de apoio** (`medicao/metricas_legibilidade.py`, `medicao/experimentos/go_biblioteca_padrao.py`, `medicao/experimentos/python_mesma_linguagem.py`): a IA escreveu o texto da análise (legibilidade, expressividade, desempenho e conclusão) e os scripts que calculam as métricas de legibilidade e rodam os experimentos de mesma linguagem e de biblioteca padrão.

**Resumo dos pedidos feitos:**
- Unificar o harness de medição de Python e Java e criar um único comando que roda as três implementações e compara com o gabarito.
- Auxiliar na redação do `AUDITORIA.md` a partir da execução da versão gerada por IA.
- Redigir o `ANALISE.md` a partir das medições e dos experimentos exigidos pela seção 7 do enunciado.

**O que foi verificado por nós:**
- `make test` rodado na nossa máquina (todos os casos passando).
- Saída do `make bench` colada no `ANALISE.md` a partir da execução na nossa máquina. *(confirmar antes de entregar)*
- Números do `ANALISE.md` marcados como medidos no ambiente da IA (escala da pergunta 4, experimentos de mesma linguagem e de biblioteca padrão, limite de recursão) foram reexecutados por nós. *(confirmar antes de entregar)*

**O que não foi feito pela IA:**
- O teste de leitura com pessoa de outro trio (seção 7) e a decisão de quem escreveu e revisou cada parte.
- A parte em Go.