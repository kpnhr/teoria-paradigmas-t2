import json
from typing import Tuple
from modelos import Disciplina, OfertaDisciplina


def para_disciplina(dados: dict) -> Disciplina:
    return Disciplina(
        codigo=dados["codigo"],
        nome=dados["nome"],
        carga_horaria=dados["ch"],
        prerequisitos=tuple(dados.get("prerequisitos", ())),
    )


def para_oferta(dados: dict) -> OfertaDisciplina:
    return OfertaDisciplina(
        codigo=dados["codigo"],
        horarios=frozenset(map(_para_horario, dados["horarios"])),
    )


def _para_horario(dados: dict) -> Tuple[str, str]:
    return (dados["dia"], dados["turno"])


def ler_matriz(caminho: str) -> Tuple[Disciplina, ...]:
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    return tuple(map(para_disciplina, bruto["disciplinas"]))


def ler_oferta(caminho: str) -> Tuple[OfertaDisciplina, ...]:
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    return tuple(map(para_oferta, bruto["oferta"]))

def ler_historico_e_teto(caminho: str):
    with open(caminho, encoding="utf-8") as arquivo:
        bruto = json.load(arquivo)
    historico = frozenset(bruto["aprovadas"])
    teto = bruto["teto_ch"]
    return historico, teto