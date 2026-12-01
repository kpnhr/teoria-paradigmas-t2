# Arnês de medição

Esta pasta contém o gerador da matriz ampliada e os scripts para medir a versão funcional em Python.

## Executar tudo

Na pasta raiz `test-python`, execute:

```powershell
python medicao/executar_medicoes.py
```

O comando gera os arquivos em `medicao/dados_ampliados/`, realiza as medições fria e quente e salva as amostras em `medicao/resultados/`.

## Gerar somente os dados ampliados

```powershell
python medicao/gerar_matriz.py
```

Padrões: matriz com 200 disciplinas e oferta com 12 disciplinas. O parâmetro da oferta aceita de 1 a 16 disciplinas:

```powershell
python medicao/gerar_matriz.py --disciplinas 200 --oferta 16
```

O enunciado estabelece o limite máximo de 16 para a oferta. O padrão 12 foi escolhido para manter a busca combinatória da pergunta 4 viável durante as 1.000 iterações do regime quente.

## O que é medido

- **Frio (ponta a ponta):** 20 execuções por padrão, cada uma inicia um novo processo Python. O tempo inclui inicialização do interpretador, leitura dos JSONs, cálculos e geração da saída.
- **Quente (em regime):** os dados são carregados uma única vez e as quatro perguntas são executadas 1.000 vezes dentro do mesmo processo. As primeiras 100 iterações são descartadas e as 900 restantes são cronometradas individualmente.
- Em cada regime são apresentados mediana, mínimo, primeiro quartil (Q1), terceiro quartil (Q3) e intervalo interquartil (IQR = Q3 - Q1). As amostras brutas também são salvas em JSON.

Na implementação Python não existe aquecimento de JIT como em algumas máquinas virtuais. As iterações descartadas seguem o protocolo de medição do enunciado e reduzem a influência de efeitos iniciais do processo e do sistema.

## Dados gerados

A matriz é uma cadeia de pré-requisitos sem ciclos, com 200 disciplinas por padrão. A ordem dos registros é invertida para que a validação percorra uma cadeia longa. A oferta contém disciplinas cujos pré-requisitos constam no histórico. As disciplinas ofertadas são agrupadas em pares com horários conflitantes para exercitar a busca da pergunta 4.

Os arquivos gerados são sintéticos e ficam separados dos dados originais do professor.

## Integração da versão Go

A pasta/código Go ainda não está neste pacote. Para medir a implementação Go corretamente, precisamos adaptar o arnês ao executável real: no regime frio, compilar antes das amostras e cronometrar cada inicialização do binário; no regime quente, o próprio processo Go precisa repetir internamente as quatro perguntas 1.000 vezes e devolver as amostras medidas. Executar `go run` repetidamente não representa corretamente o regime quente.
