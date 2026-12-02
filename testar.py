#!/usr/bin/env python3
"""Roda as três implementações nos cinco casos do enunciado e compara com saidas_esperadas.json.

Uso (na raiz do projeto, depois de `make build`):  python3 testar.py
Código de saída: 0 se todas as combinações batem com o gabarito; 1 caso contrário.
"""

import json
import sys

from implementacoes import CASOS, DADOS, IMPLEMENTACOES, RAIZ


def diferencas(esperado: dict, obtido) -> str:
    if not isinstance(obtido, dict):
        return f"a saída não é um objeto JSON: {str(obtido)[:80]}"
    partes = []
    for chave in sorted(set(esperado) | set(obtido)):
        if chave not in obtido:
            partes.append(f"falta a chave {chave!r}")
        elif chave not in esperado:
            partes.append(f"chave inesperada {chave!r}")
        elif obtido[chave] != esperado[chave]:
            partes.append(f"{chave}: esperado {json.dumps(esperado[chave])[:70]} obtido {json.dumps(obtido[chave])[:70]}")
    return "; ".join(partes)


def conferir(implementacao, caso, gabarito) -> str:
    nome, matriz, historico = caso
    processo = implementacao.executar(DADOS / matriz, DADOS / "oferta.json", DADOS / historico, timeout=120)
    if processo.returncode != 0:
        linhas = processo.stderr.strip().splitlines() or ["sem mensagem de erro"]
        return f"ERRO: {linhas[-1]}"
    try:
        obtido = json.loads(processo.stdout)
    except json.JSONDecodeError as erro:
        return f"ERRO: a saída não é JSON ({erro})"
    return "OK" if obtido == gabarito[nome] else f"DIVERGE: {diferencas(gabarito[nome], obtido)}"


def main() -> int:
    caminho = RAIZ / "saidas_esperadas.json"
    if not caminho.is_file():
        print(f"Não encontrei {caminho}.")
        return 2
    gabarito = json.loads(caminho.read_text(encoding="utf-8"))

    faltando = [m for m in (i.ausente() for i in IMPLEMENTACOES) if m]
    if faltando:
        print("\n".join(faltando))
        return 2

    resultados = {
        (i.nome, caso[0]): conferir(i, caso, gabarito) for i in IMPLEMENTACOES for caso in CASOS
    }

    larguras = [max(len(i.rotulo), 7) for i in IMPLEMENTACOES]
    print("Caso   " + "  ".join(i.rotulo.ljust(w) for i, w in zip(IMPLEMENTACOES, larguras)))
    for caso in CASOS:
        celulas = [resultados[(i.nome, caso[0])].split(":")[0].ljust(w) for i, w in zip(IMPLEMENTACOES, larguras)]
        print(f"{caso[0]:<6} " + "  ".join(celulas))

    falhas = {chave: texto for chave, texto in resultados.items() if texto != "OK"}
    for (impl, caso), texto in falhas.items():
        print(f"\n[{impl} / {caso}] {texto}")

    total = len(resultados)
    print(f"\n{total - len(falhas)} de {total} combinações batem com o gabarito.")
    return 0 if not falhas else 1


if __name__ == "__main__":
    sys.exit(main())
