"""Gera uma matriz sintética ampliada e uma oferta pequena para benchmark."""

import argparse
import json
from itertools import product
from pathlib import Path

PASTA_MEDICAO = Path(__file__).resolve().parent
PASTA_DADOS = PASTA_MEDICAO / "dados_ampliados"


def codigo_disciplina(indice: int) -> str:
    return f"CC{indice:04d}"


def gravar_json(caminho: Path, conteudo: dict) -> None:
    caminho.parent.mkdir(parents=True, exist_ok=True)
    caminho.write_text(
        json.dumps(conteudo, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )


def gerar_dados(
    qtd_disciplinas: int = 200,
    qtd_oferta: int = 12,
    pasta_saida: Path = PASTA_DADOS,
) -> dict:
    """Cria os três arquivos JSON usados na medição.

    A matriz tem uma cadeia acíclica de pré-requisitos. A ordem é invertida
    intencionalmente para que a validação percorra uma cadeia longa logo no
    primeiro percurso. A oferta contém no máximo 16 disciplinas.
    """
    if qtd_disciplinas < 3:
        raise ValueError("A matriz precisa ter pelo menos 3 disciplinas.")
    if not 1 <= qtd_oferta <= 16:
        raise ValueError("A oferta deve conter entre 1 e 16 disciplinas.")
    if 2 * qtd_oferta >= qtd_disciplinas:
        raise ValueError(
            "A matriz precisa ter pelo menos o dobro da quantidade de disciplinas da oferta."
        )

    indices_ofertados = set(range(2, 2 * qtd_oferta + 1, 2))

    disciplinas = []
    for indice in range(qtd_disciplinas - 1, -1, -1):
        prerequisitos = [] if indice == 0 else [codigo_disciplina(indice - 1)]
        disciplinas.append(
            {
                "codigo": codigo_disciplina(indice),
                "nome": f"Disciplina de Benchmark {indice:04d}",
                "ch": 60,
                "prerequisitos": prerequisitos,
            }
        )

    # Cada par de disciplinas ofertadas compartilha dois horários. Assim,
    # o problema da grade precisa escolher uma de cada par.
    dias = ("SEG", "TER", "QUA", "QUI", "SEX", "SAB")
    turnos = ("M", "T", "N")
    horarios_disponiveis = list(product(dias, turnos))
    disciplinas_ofertadas = sorted(indices_ofertados)
    oferta = []

    for posicao, indice in enumerate(disciplinas_ofertadas):
        grupo = posicao // 2
        primeiro_horario = horarios_disponiveis[grupo * 2]
        segundo_horario = horarios_disponiveis[grupo * 2 + 1]
        oferta.append(
            {
                "codigo": codigo_disciplina(indice),
                "horarios": [
                    {"dia": primeiro_horario[0], "turno": primeiro_horario[1]},
                    {"dia": segundo_horario[0], "turno": segundo_horario[1]},
                ],
            }
        )

    # Todas as disciplinas, exceto as ofertadas, constam no histórico.
    # Logo, cada disciplina da oferta tem seu pré-requisito já aprovado.
    aprovadas = [
        codigo_disciplina(indice)
        for indice in range(qtd_disciplinas)
        if indice not in indices_ofertados
    ]

    matriz_json = {"disciplinas": disciplinas}
    oferta_json = {"oferta": oferta}
    historico_json = {"aprovadas": aprovadas, "teto_ch": qtd_oferta * 60}

    caminhos = {
        "matriz": pasta_saida / "matriz_ampliada.json",
        "oferta": pasta_saida / "oferta_ampliada.json",
        "historico": pasta_saida / "historico_ampliado.json",
    }
    gravar_json(caminhos["matriz"], matriz_json)
    gravar_json(caminhos["oferta"], oferta_json)
    gravar_json(caminhos["historico"], historico_json)
    return caminhos


def main() -> None:
    parser = argparse.ArgumentParser(description="Gera os dados ampliados do benchmark.")
    parser.add_argument("--disciplinas", type=int, default=200)
    parser.add_argument("--oferta", type=int, default=12,
                        help="Quantidade ofertada (máximo: 16; padrão: 12).")
    parser.add_argument("--saida", type=Path, default=PASTA_DADOS)
    args = parser.parse_args()

    caminhos = gerar_dados(args.disciplinas, args.oferta, args.saida)
    print(f"Matriz: {args.disciplinas} disciplinas")
    print(f"Oferta: {args.oferta} disciplinas")
    for nome, caminho in caminhos.items():
        print(f"{nome}: {caminho}")


if __name__ == "__main__":
    main()
