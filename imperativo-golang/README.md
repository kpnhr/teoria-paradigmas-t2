# Imperativo - Golang



## Teste manual
Para usar os dados padrão, execute:
```
go run .
```

Para usar outros arquivos de entrada, use as opções:
```
GLOBAL OPTIONS:
   --historico string  JSON contendo o histórico do aluno (default: "dados/historico.json")
   --matriz string     JSON contendo a matriz do curso (default: "dados/matriz.json")
   --ofertas string    JSON contendo as matérias atualmente ofertadas (default: "dados/oferta.json")
   --help, -h          show help
```
Ex.: `go run . --historico dados/caso3_historico_vazio.json`

## Testes unitários
O suite de testes automaticamente alimenta as funções implementadas com os dados de entrada do trabalho 
e os compara com as saídas esperadas.

Para executar, você [precisa ter o Go instalado](https://go.dev/doc/install). Rode:
```
go test
```
dentro dessa pasta. Os testes que falharam serão exibidos, junto com a entrada esperada (want) e recebida (got).

Você também pode usar a [extensão do VS Code](https://code.visualstudio.com/docs/languages/go) para mostrar e depurar os testes.