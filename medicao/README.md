# Medição

Um único arnês mede as três implementações com o mesmo procedimento. Requer Python 3 e as três
compiladas (`make build`). Na raiz do projeto:

```sh
make bench                              # ou: python3 medicao/executar_medicoes.py
python3 medicao/executar_medicoes.py --impl funcional --impl oo   # só algumas
```

Opções: `--disciplinas` (200), `--oferta` (12, máximo 16), `--repeticoes-frias` (20, mínimo),
`--iteracoes-quentes` (1000).

## O que é feito

1. `gerar_matriz.py` gera a matriz ampliada em `dados_ampliados/` (determinística).
2. Confere que as três dão a mesma resposta nesses dados; se divergirem, aborta.
3. **Frio:** cada implementação roda em 20 processos novos; o tempo inclui a inicialização
   (máquina virtual ou interpretador), a leitura dos arquivos e a impressão.
4. **Quente:** roda com `T2_BENCH=1000`. Cada implementação executa as quatro perguntas 1000 vezes
   no mesmo processo, descarta 100 execuções de aquecimento e devolve o tempo de cada uma.
5. Calcula mediana, mínimo, Q1, Q3 e IQR (`estatisticas.py`) e salva as amostras brutas, com dados da
   máquina e versões, em `resultados/medicao_AAAAMMDD_HHMMSS.json`.

## Cuidados para a análise

- Rodem as três **na mesma execução**, na mesma máquina, ligada na tomada e com outros programas fechados.
- A diferença entre elas mede também Go, Python e a JVM, não só o paradigma.
- A pergunta 4 é cronometrada junto com o cálculo das liberadas (Python e Java); confira se o Go
  segue a mesma definição (hoje ele inclui também a detecção de ciclo).
- Os tempos do quente vêm de `time.time()` (Python), `time.Now()` (Go) e `System.nanoTime()` (Java).
