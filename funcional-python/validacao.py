from typing import Dict, FrozenSet, Optional, Tuple
from modelos import Disciplina
from calculos import prerequisitos_de


def visitar(codigo, mapa, pilha, concluidos):
    if codigo in pilha:
        return pilha[pilha.index(codigo):] + (codigo,), concluidos
    if codigo in concluidos:
        return None, concluidos
    prerequisitos = prerequisitos_de(codigo, mapa)
    return visitar_prerequisitos(prerequisitos, mapa, pilha + (codigo,), concluidos, codigo)


def visitar_prerequisitos(
        prerequisitos, mapa, pilha, concluidos, codigo_atual):
    if not prerequisitos:
        return None, concluidos | {codigo_atual}
    ciclo, concluidos_novos = visitar(prerequisitos[0], mapa, pilha, concluidos)
    if ciclo is not None:
        return ciclo, concluidos_novos
    return visitar_prerequisitos(prerequisitos[1:], mapa, pilha, concluidos_novos, codigo_atual)

def percorrer_todos(codigos, mapa, concluidos):
    if not codigos:
        return None
    ciclo, concluidos_novos = visitar(codigos[0], mapa, (), concluidos)
    if ciclo is not None:
        return ciclo
    return percorrer_todos(codigos[1:], mapa, concluidos_novos)

def detectar_ciclo(
        matriz: Tuple[Disciplina, ...]) -> Optional[Tuple[str, ...]]: 
    mapa = dict(map(lambda disciplina: (disciplina.codigo, disciplina), matriz))
    codigos = tuple(map(lambda disciplina: disciplina.codigo, matriz))
    return percorrer_todos(codigos, mapa, frozenset())
