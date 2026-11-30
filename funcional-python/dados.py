"""
Casca impura — única parte do programa que toca o mundo externo
(sistema de arquivos). Nenhuma função de cálculo (validacao.py,
calculos.py, grade.py) chama nada daqui: só main.py conhece as duas
pontas, e é por isso que "núcleo puro, casca impura" vale a pena —
se o formato do JSON mudar, só este arquivo muda.

Schema oficial (pasta dados/ do repositório-modelo):
  matriz.json    -> {"disciplinas": [{"codigo","nome","ch","prerequisitos":[...]}, ...]}
  oferta.json    -> {"oferta": [{"codigo","horarios":[{"dia","turno"}, ...]}, ...]}
  historico.json -> {"aprovadas": [...], "teto_ch": 240}
"""
import json
from typing import Tuple

from modelos import Disciplina, OfertaDisciplina


def _para_disciplina(item: dict) -> Disciplina:
    return Disciplina(
        codigo=item["codigo"],
        nome=item["nome"],
        carga_horaria=item["ch"],
        prerequisitos=tuple(item.get("prerequisitos", ())),
    )


def _para_horario(item: dict) -> Tuple[str, str]:
    return (item["dia"], item["turno"])


def _para_oferta(item: dict) -> OfertaDisciplina:
    return OfertaDisciplina(
        codigo=item["codigo"],
        horarios=frozenset(map(_para_horario, item["horarios"])),
    )


def ler_matriz(caminho: str) -> Tuple[Disciplina, ...]:
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    return tuple(map(_para_disciplina, bruto["disciplinas"]))


def ler_oferta(caminho: str) -> Tuple[OfertaDisciplina, ...]:
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    return tuple(map(_para_oferta, bruto["oferta"]))


def ler_historico_e_teto(caminho: str):
    """Retorna (historico: frozenset[str], teto: int)."""
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    historico = frozenset(bruto["aprovadas"])
    teto = bruto["teto_ch"]
    return historico, teto
