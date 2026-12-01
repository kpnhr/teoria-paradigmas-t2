# Medição - Java orientado a objetos

Requer JDK 17 ou mais novo e Python 3. Dentro de `orientado-a-objetos-java/`:

```sh
python medicao/executar_java.py
```

O script compila o código antes de medir, gera os dados ampliados (200 disciplinas, oferta de 12) em
`dados_ampliados/` e salva as amostras em `resultados/`.

- **Frio:** 20 processos novos; inclui a máquina virtual, o carregamento de classes, a leitura e a impressão.
- **Quente:** 1.000 iterações em um processo, 100 descartadas. Cada uma responde às quatro perguntas e
  monta a resposta em memória, sem leitura de arquivo nem impressão.

São reportados mediana, mínimo, Q1, Q3 e intervalo interquartil. As amostras descartadas também são
salvas, para conferir se o JIT já tinha estabilizado.

`gerar_matriz.py` e `estatisticas.py` são cópias dos usados na medição em Python. Mantenha-os iguais,
para que as versões sejam comparadas com os mesmos dados e cálculos.
