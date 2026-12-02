# Trabalho T2 - Teoria e Paradigmas de Linguagens de Programação
Integrantes do grupo:
- Antonio Neto Pereira da Costa
- Jorran Torres Palheta
- Kauã Vitor da Silva Pinheiro
- Mickael Lopes de Souza Macedo
- Ricardo Maurício Santana Costa

## Implementações
- [Imperativa](imperativo-golang/): Go
- [Orientada a objetos](orientado-a-objetos-java/): Java 
- [Funcional](funcional-python/): Python
- [Gerada por IA](slop-golang/): Go

A documentação de cada implementação está presente em sua pasta.

## Como rodar tudo
Requer Go, JDK 17 ou mais novo, Python 3 e `make`. Na raiz do projeto:

```sh
make test    # compila as três, roda os 5 casos em cada uma e compara com saidas_esperadas.json
make bench   # mede as três (frio e quente); veja medicao/README.md
```

`make test` termina com código 0 só se as 15 combinações (3 implementações × 5 casos) baterem com o gabarito.
Para rodar um caso isolado, use `make run`, que usa os dados de `dados/`.

