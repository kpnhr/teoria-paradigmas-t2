from typing import NamedTuple, Tuple, FrozenSet

class Disciplina(NamedTuple):
    codigo: str
    nome: str
    carga_horaria: int
    prerequisitos: Tuple[str, ...]

class OfertaDisciplina(NamedTuple):
    codigo: str
    horarios: FrozenSet[Tuple[str, str]]