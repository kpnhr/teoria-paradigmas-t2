from typing import Dict, FrozenSet, Tuple
from modelos import Disciplina, OfertaDisciplina

Bloqueio = Tuple[str, Tuple[str, ...]]

def mapa_disciplinas(matriz: Tuple[Disciplina, ...]) -> Dict[str, Disciplina]:
    return dict(
        map(lambda disciplina: (disciplina.codigo, disciplina), matriz)
    )
def prerequisitos_de(codigo: str, mapa: Dict[str, Disciplina]) -> Tuple[str, ...]:
    disciplina = mapa.get(codigo)
    return disciplina.prerequisitos if disciplina else ()
def faltantes(
    codigo: str, mapa: Dict[str, Disciplina], historico: FrozenSet[str]
) -> Tuple[str, ...]:
    return tuple(sorted(filter(
        lambda prerequisito: prerequisito not in historico,
        prerequisitos_de(codigo, mapa),
    )))
def candidatas(
    oferta: Tuple[OfertaDisciplina, ...], historico: FrozenSet[str]
) -> Tuple[str, ...]:
    codigos = map(lambda disciplina: disciplina.codigo, oferta)
    return tuple(filter(lambda codigo: codigo not in historico, codigos))

def obter_liberadas(
    matriz: Tuple[Disciplina, ...],
    oferta: Tuple[OfertaDisciplina, ...],
    historico: FrozenSet[str],
) -> Tuple[str, ...]:
    mapa = mapa_disciplinas(matriz)
    return tuple(sorted(filter(
        lambda codigo: not faltantes(codigo, mapa, historico),
        candidatas(oferta, historico),
    )))
def obter_bloqueadas(
    matriz: Tuple[Disciplina, ...],
    oferta: Tuple[OfertaDisciplina, ...],
    historico: FrozenSet[str],
) -> Tuple[Bloqueio, ...]:
    mapa = mapa_disciplinas(matriz)
    com_faltantes = map(
        lambda codigo: (codigo, faltantes(codigo, mapa, historico)),
        candidatas(oferta, historico),
    )
    return tuple(sorted(filter(lambda bloqueio: bloqueio[1], com_faltantes)))
