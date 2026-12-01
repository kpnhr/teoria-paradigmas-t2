from typing import Dict, FrozenSet, Optional, Tuple
from modelos import Disciplina, OfertaDisciplina
Combinacao = Tuple[str, ...] 


def _carga_de(combinacao: Combinacao, mapa_carga: Dict[str, int]) -> int:
    return sum(map(lambda codigo: mapa_carga[codigo], combinacao))


def _horarios_de(combinacao: Combinacao, mapa_horarios: Dict[str, FrozenSet]) -> FrozenSet:
    return frozenset().union(*map(lambda codigo: mapa_horarios[codigo], combinacao))


def _cabe(
    codigo: str,
    combinacao: Combinacao,
    mapa_horarios: Dict[str, FrozenSet],
    mapa_carga: Dict[str, int],
    teto: int,
) -> bool:
    sem_conflito = not (mapa_horarios[codigo] & _horarios_de(combinacao, mapa_horarios))
    carga_total = mapa_carga[codigo] + _carga_de(combinacao, mapa_carga)
    return sem_conflito and carga_total <= teto


def _subconjuntos_validos(
    codigos: Combinacao,
    mapa_horarios: Dict[str, FrozenSet],
    mapa_carga: Dict[str, int],
    teto: int,
) -> Tuple[Combinacao, ...]:
    
    if not codigos:
        return ((),)

    primeiro, resto = codigos[0], codigos[1:]
    sem_primeiro = _subconjuntos_validos(resto, mapa_horarios, mapa_carga, teto)
    cabem = filter(
        lambda combinacao: _cabe(primeiro, combinacao, mapa_horarios, mapa_carga, teto),
        sem_primeiro,
    )
    com_primeiro = tuple(map(lambda combinacao: (primeiro,) + combinacao, cabem))
    return sem_primeiro + com_primeiro


def encontrar_maiores_grades(
    liberadas: Tuple[str, ...],
    matriz: Tuple[Disciplina, ...],
    oferta: Tuple[OfertaDisciplina, ...],
    teto: int,
) -> Tuple[Combinacao, ...]:
    mapa_carga = dict(map(lambda d: (d.codigo, d.carga_horaria), matriz))
    mapa_horarios = dict(map(lambda o: (o.codigo, o.horarios), oferta))

    codigos = tuple(sorted(liberadas))
    combinacoes = _subconjuntos_validos(codigos, mapa_horarios, mapa_carga, teto)
    tamanho_maximo = max(map(len, combinacoes))
    maximas = filter(lambda combinacao: len(combinacao) == tamanho_maximo, combinacoes)
    return tuple(sorted(maximas))
