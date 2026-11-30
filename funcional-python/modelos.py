"""
Modelos de domínio — estruturas imutáveis (núcleo puro).

Usamos NamedTuple em vez de classes com atributos mutáveis: uma vez
criada, uma Disciplina (ou OfertaDisciplina) não pode ser alterada,
só substituída por uma nova. Qualquer coleção dentro do domínio é
sempre tuple ou frozenset, nunca list ou set.
"""
from typing import FrozenSet, NamedTuple, Tuple


class Disciplina(NamedTuple):
    codigo: str
    nome: str
    carga_horaria: int
    prerequisitos: Tuple[str, ...]


class OfertaDisciplina(NamedTuple):
    codigo: str
    horarios: FrozenSet[Tuple[str, str]]
